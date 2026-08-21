package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"orbital-lidar-control/internal/airspace"
	"orbital-lidar-control/internal/service"
)

func newOrbitalControl() (*service.OrbitalControl, *airspace.Store) {
	store := airspace.NewStore()
	return service.NewOrbitalControl(store), store
}

func signedLaserRangerCalibration() airspace.LaserRangerCalibration {
	return airspace.LaserRangerCalibration{ID: "laser_ranger_calibration-1", TenantID: "tenant-a", Version: "2.4.0", Digest: "sha256:verified", StationClasses: []string{"edge-v2"}, Labels: map[string]string{"ring": "tracking_run"}, Signed: true}
}

func TestIdempotencySeparatesTenants(t *testing.T) {
	control, _ := newOrbitalControl()
	if stored, err := control.SaveIdempotentResponse("tenant-a", "POST", "/pass_windows", "request-7", []byte(`{"id":"a"}`)); err != nil || !stored {
		t.Fatalf("first response stored=%v err=%v", stored, err)
	}
	if stored, err := control.SaveIdempotentResponse("tenant-b", "POST", "/pass_windows", "request-7", []byte(`{"id":"b"}`)); err != nil || !stored {
		t.Fatalf("second tenant stored=%v err=%v", stored, err)
	}
	value, ok, err := control.LoadIdempotentResponse("tenant-b", "POST", "/pass_windows", "request-7")
	if err != nil || !ok || string(value) != `{"id":"b"}` {
		t.Fatalf("tenant-b response=%s ok=%v err=%v", value, ok, err)
	}
}

func TestIdempotencySeparatesRoutes(t *testing.T) {
	control, _ := newOrbitalControl()
	for _, path := range []string{"/pass_windows", "/laser_ranger_calibrations"} {
		stored, err := control.SaveIdempotentResponse("tenant-a", "POST", path, "request-8", []byte(path))
		if err != nil || !stored {
			t.Fatalf("path=%s stored=%v err=%v", path, stored, err)
		}
	}
	value, ok, err := control.LoadIdempotentResponse("tenant-a", "POST", "/laser_ranger_calibrations", "request-8")
	if err != nil || !ok || string(value) != "/laser_ranger_calibrations" {
		t.Fatalf("route response=%s ok=%v err=%v", value, ok, err)
	}
}

func TestCallbackIdentityIncludesLaserRangerCalibration(t *testing.T) {
	control, _ := newOrbitalControl()
	base := airspace.Callback{TenantID: "tenant-a", StationID: "station-1", LaserRangerCalibrationID: "laser_ranger_calibration-1", EventID: "callback-9", Status: "installed"}
	first, err := control.RegisterCallback(base)
	if err != nil || !first {
		t.Fatalf("first callback new=%v err=%v", first, err)
	}
	base.LaserRangerCalibrationID = "laser_ranger_calibration-2"
	second, err := control.RegisterCallback(base)
	if err != nil || !second {
		t.Fatalf("second laser_ranger_calibration callback new=%v err=%v", second, err)
	}
}

func TestEnrollmentRejectsCrossTenantLaserRangerCalibration(t *testing.T) {
	control, store := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	station := airspace.Station{ID: "station-1", TenantID: "tenant-b", Class: "edge-v2"}
	if err := control.EnrollStation(laser_ranger_calibration, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.Station(station.ID); ok {
		t.Fatal("cross-tenant station was persisted")
	}
}

func TestEnrollmentRejectsUnsupportedClass(t *testing.T) {
	control, store := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	station := airspace.Station{ID: "station-2", TenantID: laser_ranger_calibration.TenantID, Class: "legacy-v1"}
	if err := control.EnrollStation(laser_ranger_calibration, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.LaserRangerCalibration(laser_ranger_calibration.ID); ok {
		t.Fatal("laser_ranger_calibration was persisted before compatibility passed")
	}
}

func TestEnrollmentRequiresVerifiedSignature(t *testing.T) {
	control, store := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	laser_ranger_calibration.Signed = false
	station := airspace.Station{ID: "station-3", TenantID: laser_ranger_calibration.TenantID, Class: "edge-v2"}
	if err := control.EnrollStation(laser_ranger_calibration, station); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("enrollment err=%v", err)
	}
	if _, ok := store.Station(station.ID); ok {
		t.Fatal("station was enrolled with an unverified laser_ranger_calibration")
	}
}

func TestApprovalPinsLaserRangerCalibrationDigest(t *testing.T) {
	control, _ := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	pass_window := airspace.PassWindow{ID: "pass_window-1", TenantID: laser_ranger_calibration.TenantID, LaserRangerCalibrationID: laser_ranger_calibration.ID, State: "running", Version: 1}
	if err := control.ApprovePassWindow(pass_window, laser_ranger_calibration); err != nil {
		t.Fatal(err)
	}
	snapshot, ok := control.SnapshotPassWindow(pass_window.ID)
	if !ok || snapshot.ApprovedDigest != laser_ranger_calibration.Digest {
		t.Fatalf("approved digest=%q ok=%v", snapshot.ApprovedDigest, ok)
	}
}

func TestPausedPassWindowCannotDispatch(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-2", TenantID: "tenant-a", LaserRangerCalibrationID: "laser_ranger_calibration-1", ApprovedDigest: "sha256:ok", State: "paused", Version: 4}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	if err := control.Dispatch(pass_window.ID, pass_window.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("dispatch err=%v", err)
	}
	snapshot, _ := store.PassWindow(pass_window.ID)
	if snapshot.State != "paused" || snapshot.Version != pass_window.Version {
		t.Fatalf("pass_window changed=%+v", snapshot)
	}
}

func TestPromotionRequiresHealthyTrackingRuns(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-3", TenantID: "tenant-a", State: "running", RequiredHealthy: 3, Healthy: 2, Version: 1}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	if err := control.Promote(pass_window.ID, pass_window.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("promotion err=%v", err)
	}
	snapshot, _ := store.PassWindow(pass_window.ID)
	if snapshot.State != "running" {
		t.Fatalf("pass_window state=%s", snapshot.State)
	}
}

func TestPromotionRejectsFailedTrackingRun(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-4", TenantID: "tenant-a", State: "running", RequiredHealthy: 2, Healthy: 2, Failed: 1, Version: 6}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	if err := control.Promote(pass_window.ID, pass_window.Version); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("promotion err=%v", err)
	}
}

func TestRollbackUsesPreviousVersion(t *testing.T) {
	control, store := newOrbitalControl()
	station := airspace.Station{ID: "station-4", TenantID: "tenant-a", CurrentVersion: "2.4.0", PreviousVersion: "2.3.7", Generation: 9}
	if err := store.PutStation(station); err != nil {
		t.Fatal(err)
	}
	target, err := control.RollbackTarget(station.ID, station.Generation)
	if err != nil || target != station.PreviousVersion {
		t.Fatalf("rollback target=%q err=%v", target, err)
	}
}

func TestRollbackRejectsStaleGeneration(t *testing.T) {
	control, store := newOrbitalControl()
	station := airspace.Station{ID: "station-5", TenantID: "tenant-a", CurrentVersion: "2.4.0", PreviousVersion: "2.3.7", Generation: 12}
	if err := store.PutStation(station); err != nil {
		t.Fatal(err)
	}
	if _, err := control.RollbackTarget(station.ID, 11); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("rollback err=%v", err)
	}
}

func TestSafetyAlertStaysOpenWhileAlertsRemain(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-5", TenantID: "tenant-a", State: "paused"}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	if err := control.CloseSafetyAlert(pass_window.ID, 2); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("close err=%v", err)
	}
}

func TestSafetyAlertStaysOpenDuringRollback(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-6", TenantID: "tenant-a", State: "rolling_back"}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	if err := control.CloseSafetyAlert(pass_window.ID, 0); !errors.Is(err, airspace.ErrConflict) {
		t.Fatalf("close err=%v", err)
	}
}

func TestLaserRangerCalibrationSnapshotDoesNotShareLabels(t *testing.T) {
	control, store := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	if err := store.PutLaserRangerCalibration(laser_ranger_calibration); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotLaserRangerCalibration(laser_ranger_calibration.ID)
	snapshot.Labels["ring"] = "fleet"
	again, _ := control.SnapshotLaserRangerCalibration(laser_ranger_calibration.ID)
	if again.Labels["ring"] != "tracking_run" || laser_ranger_calibration.Labels["ring"] != "tracking_run" {
		t.Fatalf("labels leaked: stored=%v input=%v", again.Labels, laser_ranger_calibration.Labels)
	}
}

func TestLaserRangerCalibrationSnapshotDoesNotShareClasses(t *testing.T) {
	control, store := newOrbitalControl()
	laser_ranger_calibration := signedLaserRangerCalibration()
	if err := store.PutLaserRangerCalibration(laser_ranger_calibration); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotLaserRangerCalibration(laser_ranger_calibration.ID)
	snapshot.StationClasses[0] = "legacy-v1"
	again, _ := control.SnapshotLaserRangerCalibration(laser_ranger_calibration.ID)
	if again.StationClasses[0] != "edge-v2" || laser_ranger_calibration.StationClasses[0] != "edge-v2" {
		t.Fatalf("classes leaked: stored=%v input=%v", again.StationClasses, laser_ranger_calibration.StationClasses)
	}
}

func TestPassWindowSnapshotDoesNotShareStations(t *testing.T) {
	control, store := newOrbitalControl()
	pass_window := airspace.PassWindow{ID: "pass_window-7", TenantID: "tenant-a", StationIDs: []string{"station-1", "station-2"}}
	if err := store.PutPassWindow(pass_window); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := control.SnapshotPassWindow(pass_window.ID)
	snapshot.StationIDs[0] = "station-x"
	again, _ := control.SnapshotPassWindow(pass_window.ID)
	if again.StationIDs[0] != "station-1" || pass_window.StationIDs[0] != "station-1" {
		t.Fatalf("stations leaked: stored=%v input=%v", again.StationIDs, pass_window.StationIDs)
	}
}

func TestRestoredLabelsAreWritableAndIsolated(t *testing.T) {
	control, _ := newOrbitalControl()
	snapshot := map[string]string{"ring": "tracking_run"}
	restored := control.RestoreLaserRangerCalibrationLabels(snapshot)
	restored["region"] = "north"
	restored["ring"] = "fleet"
	if snapshot["ring"] != "tracking_run" || snapshot["region"] != "" {
		t.Fatalf("snapshot was mutated: %v", snapshot)
	}
}

func TestRetryWaitStopsOnCancellation(t *testing.T) {
	control, _ := newOrbitalControl()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	err := control.WaitRetry(ctx, time.Second)
	if !errors.Is(err, context.Canceled) || time.Since(started) > 200*time.Millisecond {
		t.Fatalf("wait err=%v elapsed=%s", err, time.Since(started))
	}
}

func TestDownloadContextKeepsParentCancellation(t *testing.T) {
	control, _ := newOrbitalControl()
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	err := control.RunDownload(parent, time.Minute, func(ctx context.Context) error { return ctx.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("download err=%v", err)
	}
}

func TestWorkerLeaseRejectsForeignRelease(t *testing.T) {
	control, _ := newOrbitalControl()
	now := time.Now()
	if !control.AcquireWorker("worker-a", now, time.Minute) {
		t.Fatal("worker-a did not acquire lease")
	}
	if control.ReleaseWorker("worker-b") {
		t.Fatal("worker-b released worker-a lease")
	}
	if control.AcquireWorker("worker-b", now.Add(time.Second), time.Minute) {
		t.Fatal("worker-b acquired an active foreign lease")
	}
}

func TestExpiredWorkerLeaseCannotRenew(t *testing.T) {
	control, _ := newOrbitalControl()
	now := time.Now()
	if !control.AcquireWorker("worker-a", now, time.Second) {
		t.Fatal("worker-a did not acquire lease")
	}
	if control.RenewWorker("worker-a", now.Add(time.Second), time.Minute) {
		t.Fatal("expired lease was renewed")
	}
	if !control.AcquireWorker("worker-b", now.Add(time.Second), time.Minute) {
		t.Fatal("worker-b could not take expired lease")
	}
}

func TestConcurrentLaneCapacityDoesNotOversubscribe(t *testing.T) {
	control, _ := newOrbitalControl()
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for range 2 {
		go func() {
			ready.Done()
			<-start
			results <- control.ReserveLane("tenant-a", "north", 1)
		}()
	}
	ready.Wait()
	close(start)
	var successes int
	for range 2 {
		if err := <-results; err == nil {
			successes++
		}
	}
	if successes != 1 || control.LaneUsage("tenant-a", "north") != 1 {
		t.Fatalf("successes=%d used=%d", successes, control.LaneUsage("tenant-a", "north"))
	}
}

func TestSessionCannotCrossTenant(t *testing.T) {
	control, store := newOrbitalControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-1", TenantID: "tenant-a", UserID: "operator-1", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-1", "tenant-b", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestExpiredSessionCannotAuthorize(t *testing.T) {
	control, store := newOrbitalControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-2", TenantID: "tenant-a", UserID: "operator-2", Role: "release_manager", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-2", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	control, store := newOrbitalControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-3", TenantID: "tenant-a", UserID: "operator-3", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if !control.Logout("token-3", now) {
		t.Fatal("logout did not revoke token")
	}
	if err := control.Authenticate("token-3", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("authentication err=%v", err)
	}
}

func TestRoleChangeUpdatesAuthorization(t *testing.T) {
	control, store := newOrbitalControl()
	now := time.Now()
	if err := store.PutSession(airspace.Session{Token: "token-4", TenantID: "tenant-a", UserID: "operator-4", Role: "release_manager", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := control.ChangeRole("token-4", "auditor"); err != nil {
		t.Fatal(err)
	}
	if err := control.Authenticate("token-4", "tenant-a", "release_manager", now); !errors.Is(err, airspace.ErrUnauthorized) {
		t.Fatalf("old role authentication err=%v", err)
	}
	if err := control.Authenticate("token-4", "tenant-a", "auditor", now); err != nil {
		t.Fatalf("new role authentication err=%v", err)
	}
}

func TestStationQueryDoesNotCrossTenant(t *testing.T) {
	control, store := newOrbitalControl()
	for _, station := range []airspace.Station{{ID: "station-a", TenantID: "tenant-a", Class: "edge-v2"}, {ID: "station-b", TenantID: "tenant-b", Class: "edge-v2"}} {
		if err := store.PutStation(station); err != nil {
			t.Fatal(err)
		}
	}
	page := control.Stations(airspace.Query{TenantID: "tenant-a", Limit: 10})
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].TenantID != "tenant-a" {
		t.Fatalf("page=%+v", page)
	}
}

func TestStationQueryTotalUsesClassFilter(t *testing.T) {
	control, store := newOrbitalControl()
	for _, station := range []airspace.Station{{ID: "station-a", TenantID: "tenant-a", Class: "edge-v2"}, {ID: "station-b", TenantID: "tenant-a", Class: "gateway-v3"}} {
		if err := store.PutStation(station); err != nil {
			t.Fatal(err)
		}
	}
	page := control.Stations(airspace.Query{TenantID: "tenant-a", Class: "edge-v2", Limit: 10})
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Class != "edge-v2" {
		t.Fatalf("page=%+v", page)
	}
}

func TestSignatureErrorKeepsHTTPClassification(t *testing.T) {
	control, _ := newOrbitalControl()
	err := airspace.WrapOperation("publish", &airspace.SignatureError{Digest: "sha256:bad", Cause: airspace.ErrConflict})
	status, code := control.ErrorResponse(err)
	if status != 422 || code != "signature_invalid" {
		t.Fatalf("status=%d code=%s err=%v", status, code, err)
	}
}
