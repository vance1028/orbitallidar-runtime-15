package integration

import (
	"errors"
	"testing"
	"time"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

func TestPassWindowProgressCountsEachOrbitalStationRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "progress"}, service.CreatePassWindowRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "P-1", AirspaceLane: "A", RequiredSuccesses: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateConjunctionJob(ctx, repository.ConjunctionJobInput{PassWindowID: pass_window.PassWindow.ID, OrbitalStationID: pass_window.OrbitalStationIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.PassWindowProgress(ctx, pass_window.PassWindow.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.OrbitalStations != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsPassWindowConjunctionJobs(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePassWindowResponse {
		pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: code}, service.CreatePassWindowRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
			OrbitalStations: []repository.OrbitalStationInput{{Code: code + "-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return pass_window
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ pass_window, orbital_station, code string }{{first.PassWindow.ID, first.OrbitalStationIDs[0], "REPORT-S1"}, {second.PassWindow.ID, second.OrbitalStationIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateConjunctionJob(ctx, repository.ConjunctionJobInput{PassWindowID: item.pass_window, OrbitalStationID: item.orbital_station, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.PassWindow.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].PassWindowID != first.PassWindow.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestOrbitalWindowRejectsConjunctionJobsThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "orbital_window"}, service.CreatePassWindowRequest{
		Code: "ROUND-READY", Name: "OrbitalWindow", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "B-1", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateConjunctionJob(ctx, service.RequestMeta{RequestID: "task"}, repository.ConjunctionJobInput{PassWindowID: pass_window.PassWindow.ID, OrbitalStationID: pass_window.OrbitalStationIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateOrbitalWindow(ctx, service.RequestMeta{RequestID: "orbital_window-create"}, repository.OrbitalWindowInput{Code: "B-1", Method: "daily-orbital_station", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var orbital_windows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM orbital_windows WHERE code='B-1'`).Scan(&orbital_windows); err != nil {
		t.Fatal(err)
	}
	if orbital_windows != 0 {
		t.Fatalf("partial orbital_window count=%d", orbital_windows)
	}
}

func TestOrbitalWindowAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	orbital_windowID, err := repo.CreateOrbitalWindow(ctx, repository.OrbitalWindowInput{Code: "STATE-B", Method: "daily-orbital_station", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteOrbitalWindow(ctx, orbital_windowID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("orbital_window err=%v", err)
	}
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repo)
	now := time.Now().UTC()
	pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreatePassWindowRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "A-1", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(pass_window.PassWindow.ID, pass_window.OrbitalStationIDs[0], station_operator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestConjunctionJobRejectsOrbitalStationFromAnotherPassWindow(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePassWindowResponse {
		pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: code}, service.CreatePassWindowRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
			OrbitalStations: []repository.OrbitalStationInput{{Code: code + "-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return pass_window
	}
	first := create("PLAN-A")
	second := create("PLAN-B")
	_, err := svc.CreateConjunctionJob(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.ConjunctionJobInput{
		PassWindowID: first.PassWindow.ID, OrbitalStationID: second.OrbitalStationIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM conjunction_jobs WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredConjunctionJobReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "expiry-pass_window"}, service.CreatePassWindowRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "EXPIRY-MANAGED_DEVICE", AirspaceLane: "A", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO conjunction_jobs(id,pass_window_id,orbital_station_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, pass_window.PassWindow.ID, pass_window.OrbitalStationIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredConjunctionJobs(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM conjunction_jobs WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ConjunctionJobRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
