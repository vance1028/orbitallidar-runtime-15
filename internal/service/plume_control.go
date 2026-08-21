package service

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/airspace"
)

type OrbitalControl struct {
	store    *airspace.Store
	capacity *airspace.Capacity
	lease    airspace.Lease
}

func NewOrbitalControl(store *airspace.Store) *OrbitalControl {
	if store == nil {
		store = airspace.NewStore()
	}
	return &OrbitalControl{store: store, capacity: airspace.NewCapacity()}
}

func (c *OrbitalControl) Store() *airspace.Store { return c.store }

func (c *OrbitalControl) SaveIdempotentResponse(tenantID, method, path, key string, response []byte) (bool, error) {
	scope, err := airspace.IdempotencyKey(tenantID, method, path, key)
	if err != nil {
		return false, err
	}
	return c.store.SaveIdempotent(scope, response), nil
}

func (c *OrbitalControl) LoadIdempotentResponse(tenantID, method, path, key string) ([]byte, bool, error) {
	scope, err := airspace.IdempotencyKey(tenantID, method, path, key)
	if err != nil {
		return nil, false, err
	}
	value, ok := c.store.Idempotent(scope)
	return value, ok, nil
}

func (c *OrbitalControl) RegisterCallback(callback airspace.Callback) (bool, error) {
	return c.store.RecordCallback(callback)
}

func (c *OrbitalControl) EnrollStation(laser_ranger_calibration airspace.LaserRangerCalibration, station airspace.Station) error {
	if err := airspace.LaserRangerCalibrationSupports(laser_ranger_calibration, station); err != nil {
		return err
	}
	if err := c.store.PutLaserRangerCalibration(laser_ranger_calibration); err != nil {
		return err
	}
	return c.store.PutStation(station)
}

func (c *OrbitalControl) ApprovePassWindow(pass_window airspace.PassWindow, laser_ranger_calibration airspace.LaserRangerCalibration) error {
	if pass_window.TenantID != laser_ranger_calibration.TenantID || pass_window.LaserRangerCalibrationID != laser_ranger_calibration.ID || !laser_ranger_calibration.Signed {
		return fmt.Errorf("pass_window laser_ranger_calibration approval is invalid: %w", airspace.ErrConflict)
	}
	pass_window.ApprovedDigest = laser_ranger_calibration.Digest
	return c.store.PutPassWindow(pass_window)
}

func (c *OrbitalControl) Dispatch(pass_windowID string, expectedVersion int64) error {
	return c.store.UpdatePassWindow(pass_windowID, expectedVersion, func(pass_window *airspace.PassWindow) error {
		if err := airspace.CanDispatch(*pass_window); err != nil {
			return err
		}
		pass_window.State = "dispatching"
		return nil
	})
}

func (c *OrbitalControl) Promote(pass_windowID string, expectedVersion int64) error {
	return c.store.UpdatePassWindow(pass_windowID, expectedVersion, func(pass_window *airspace.PassWindow) error {
		if err := airspace.CanPromote(*pass_window); err != nil {
			return err
		}
		pass_window.State = "promoted"
		return nil
	})
}

func (c *OrbitalControl) ReserveLane(tenantID, lane string, limit int) error {
	if tenantID == "" || lane == "" {
		return fmt.Errorf("airspace lane scope is missing: %w", airspace.ErrInvalid)
	}
	return c.capacity.Reserve(tenantID+"\x00"+lane, limit)
}

func (c *OrbitalControl) LaneUsage(tenantID, lane string) int {
	return c.capacity.Used(tenantID + "\x00" + lane)
}

func (c *OrbitalControl) AcquireWorker(owner string, now time.Time, ttl time.Duration) bool {
	return c.lease.Acquire(owner, now, ttl)
}

func (c *OrbitalControl) RenewWorker(owner string, now time.Time, ttl time.Duration) bool {
	return c.lease.Renew(owner, now, ttl)
}

func (c *OrbitalControl) ReleaseWorker(owner string) bool { return c.lease.Release(owner) }

func (c *OrbitalControl) Authenticate(token, tenantID, role string, now time.Time) error {
	session, ok := c.store.Session(token)
	if !ok {
		return fmt.Errorf("session not found: %w", airspace.ErrUnauthorized)
	}
	return airspace.AuthorizeSession(session, tenantID, role, now)
}

func (c *OrbitalControl) ChangeRole(token, nextRole string) error {
	session, ok := c.store.Session(token)
	if !ok {
		return fmt.Errorf("session not found: %w", airspace.ErrUnauthorized)
	}
	next, err := airspace.RotateRole(session, nextRole)
	if err != nil {
		return err
	}
	return c.store.PutSession(next)
}

func (c *OrbitalControl) Logout(token string, now time.Time) bool {
	return c.store.RevokeSession(token, now)
}

func (c *OrbitalControl) Stations(query airspace.Query) airspace.Page[airspace.Station] {
	return c.store.QueryStations(query)
}

func (c *OrbitalControl) RecordAudit(event airspace.Event) error {
	return c.store.AppendEvent(event)
}

func (c *OrbitalControl) RunDownload(ctx context.Context, timeout time.Duration, download func(context.Context) error) error {
	operationCtx, cancel := airspace.DerivedOperationContext(ctx, timeout)
	defer cancel()
	return download(operationCtx)
}

func (c *OrbitalControl) WaitRetry(ctx context.Context, delay time.Duration) error {
	return airspace.WaitBackoff(ctx, delay)
}

func (c *OrbitalControl) SnapshotLaserRangerCalibration(id string) (airspace.LaserRangerCalibration, bool) {
	return c.store.LaserRangerCalibration(id)
}

func (c *OrbitalControl) SnapshotPassWindow(id string) (airspace.PassWindow, bool) {
	return c.store.PassWindow(id)
}

func (c *OrbitalControl) RestoreLaserRangerCalibrationLabels(snapshot map[string]string) map[string]string {
	return airspace.RestoreLabels(snapshot)
}

func (c *OrbitalControl) ErrorResponse(err error) (int, string) {
	return airspace.ClassifyError(err)
}

func (c *OrbitalControl) CloseSafetyAlert(pass_windowID string, openAlerts int) error {
	pass_window, ok := c.store.PassWindow(pass_windowID)
	if !ok {
		return fmt.Errorf("pass_window not found: %w", airspace.ErrConflict)
	}
	return airspace.CanCloseAlert(pass_window, openAlerts)
}

func (c *OrbitalControl) RollbackTarget(stationID string, expectedGeneration int64) (string, error) {
	station, ok := c.store.Station(stationID)
	if !ok {
		return "", fmt.Errorf("station not found: %w", airspace.ErrConflict)
	}
	if err := airspace.CheckGeneration(station, expectedGeneration); err != nil {
		return "", err
	}
	return airspace.RollbackVersion(station)
}
