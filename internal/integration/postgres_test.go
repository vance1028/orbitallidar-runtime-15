package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"orbital-lidar-control/internal/db"
	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, conjunction_incidents, ranging_reports, orbital_window_items, orbital_windows, observation_events, conjunction_jobs, orbital_stations, pass_windows, station_operators, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertStationOperator(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO station_operators(id,name,role) VALUES ($1,$2,$3)`, id, "Test StationOperator", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, station_operator string) (service.CreatePassWindowResponse, domain.ConjunctionJob) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	pass_window, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreatePassWindowRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "N-01", AirspaceLane: "A-101", RequiredSuccesses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SchedulePassWindow(ctx, service.RequestMeta{RequestID: "req-schedule"}, pass_window.PassWindow.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivatePassWindow(ctx, service.RequestMeta{RequestID: "req-collect"}, pass_window.PassWindow.ID, 2); err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateConjunctionJob(ctx, service.RequestMeta{RequestID: "req-task"}, repository.ConjunctionJobInput{PassWindowID: pass_window.PassWindow.ID, OrbitalStationID: pass_window.OrbitalStationIDs[0], TaskCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteConjunctionJob(ctx, service.RequestMeta{RequestID: "req-collect-task"}, task.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivationConjunctionJob(ctx, service.RequestMeta{RequestID: "req-activation"}, repository.ActivationInput{ConjunctionJobID: task.ID, To: station_operator, Location: "A-101", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptConjunctionJob(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.ActivationInput{ConjunctionJobID: task.ID, To: station_operator, Location: "OrbitalStation bay", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListConjunctionJobs(ctx, 0, 10, pass_window.PassWindow.ID, domain.ConjunctionJobAccepted)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("task listing = %+v, %v", page, err)
	}
	return pass_window, page.Items[0]
}

func TestConjunctionJobWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	pass_window, task := createWorkflow(t, ctx, svc, station_operator)
	if pass_window.PassWindow.Status != domain.PassWindowDraft {
		t.Fatalf("created pass_window status = %s", pass_window.PassWindow.Status)
	}
	if task.Status != domain.ConjunctionJobAccepted {
		t.Fatalf("task status = %s", task.Status)
	}
	if task.Version != 4 {
		t.Fatalf("task version = %d", task.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, task.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestPassWindowCreationRollsBackWhenASecondOrbitalStationViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "safety_supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreatePassWindow(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreatePassWindowRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: station_operator,
		OrbitalStations: []repository.OrbitalStationInput{{Code: "GOOD", AirspaceLane: "A", RequiredSuccesses: 1}, {Code: "BAD", AirspaceLane: "B", RequiredSuccesses: 0}},
	})
	if err == nil {
		t.Fatal("invalid second orbital_station was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pass_windows WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("pass_window survived rollback: %d", count)
	}
}

func TestConcurrentConjunctionJobTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	pass_window, task := createWorkflow(t, ctx, svc, station_operator)
	_ = pass_window
	// The workflow leaves the task at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveConjunctionJob(ctx, task.ID, domain.ConjunctionJobInProgress, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	station_operator := insertStationOperator(t, ctx, pool, "orbital_station_operator")
	svc := service.New(repository.NewPostgres(pool))
	_, task := createWorkflow(t, ctx, svc, station_operator)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetConjunctionJob(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TaskCode != "S-001" || loaded.Status != domain.ConjunctionJobAccepted {
		t.Fatalf("reopened task = %+v", loaded)
	}
}
