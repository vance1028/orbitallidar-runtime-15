package integration

import (
	"testing"

	"github.com/google/uuid"
	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

func TestStationOperatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingStationOperator := uuid.NewString()
	_, err := svc.RegisterStationOperator(ctx, service.RequestMeta{RequestID: "rollback", StationOperatorID: &missingStationOperator}, "Rollback StationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("station_operator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM station_operators WHERE name='Rollback StationOperator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("station_operator survived audit rollback: %d", count)
	}
}

func TestOrbitalWindowTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	orbital_windowID, err := repo.CreateOrbitalWindow(ctx, repository.OrbitalWindowInput{Code: "ROLLBACK-ROUND", Method: "daily-orbital_station", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingStationOperator := uuid.NewString()
	err = service.New(repo).StartOrbitalWindow(ctx, service.RequestMeta{RequestID: "rollback", StationOperatorID: &missingStationOperator}, orbital_windowID, 1)
	if err == nil {
		t.Fatal("orbital_window transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM orbital_windows WHERE id=$1`, orbital_windowID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.OrbitalWindowQueued) || version != 1 {
		t.Fatalf("orbital_window survived audit rollback: status=%s version=%d", status, version)
	}
}
