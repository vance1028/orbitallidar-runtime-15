package airspace

import (
	"fmt"
	"slices"
	"strings"
)

func IdempotencyKey(tenantID, method, path, key string) (string, error) {
	values := []string{tenantID, method, path, key}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return "", fmt.Errorf("idempotency scope is incomplete: %w", ErrInvalid)
		}
	}
	return strings.Join(values, "\x00"), nil
}

func CallbackKey(callback Callback) (string, error) {
	if callback.TenantID == "" || callback.StationID == "" || callback.LaserRangerCalibrationID == "" || callback.EventID == "" {
		return "", fmt.Errorf("callback identity is incomplete: %w", ErrInvalid)
	}
	return strings.Join([]string{callback.TenantID, callback.StationID, callback.LaserRangerCalibrationID, callback.EventID}, "\x00"), nil
}

func LaserRangerCalibrationSupports(laser_ranger_calibration LaserRangerCalibration, station Station) error {
	if laser_ranger_calibration.TenantID != station.TenantID {
		return fmt.Errorf("laser_ranger_calibration and station tenants differ: %w", ErrConflict)
	}
	if !laser_ranger_calibration.Signed || laser_ranger_calibration.Digest == "" {
		return fmt.Errorf("laser_ranger_calibration signature is not verified: %w", ErrConflict)
	}
	if !slices.Contains(laser_ranger_calibration.StationClasses, station.Class) {
		return fmt.Errorf("laser_ranger_calibration does not support station class %s: %w", station.Class, ErrConflict)
	}
	return nil
}

func CanDispatch(pass_window PassWindow) error {
	if pass_window.State != "running" {
		return fmt.Errorf("pass_window %s cannot dispatch from %s: %w", pass_window.ID, pass_window.State, ErrConflict)
	}
	if pass_window.ApprovedDigest == "" {
		return fmt.Errorf("pass_window %s has no approved laser_ranger_calibration digest: %w", pass_window.ID, ErrConflict)
	}
	return nil
}

func CanPromote(pass_window PassWindow) error {
	if pass_window.State != "running" {
		return fmt.Errorf("pass_window %s is not running: %w", pass_window.ID, ErrConflict)
	}
	if pass_window.Failed > 0 || pass_window.Healthy < pass_window.RequiredHealthy {
		return fmt.Errorf("tracking_run health gate is not satisfied: %w", ErrConflict)
	}
	return nil
}

func RollbackVersion(station Station) (string, error) {
	if station.PreviousVersion == "" || station.PreviousVersion == station.CurrentVersion {
		return "", fmt.Errorf("station %s has no rollback target: %w", station.ID, ErrConflict)
	}
	return station.PreviousVersion, nil
}

func CheckGeneration(station Station, expected int64) error {
	if expected <= 0 || station.Generation != expected {
		return fmt.Errorf("station generation changed: %w", ErrConflict)
	}
	return nil
}

func CanCloseAlert(pass_window PassWindow, openAlerts int) error {
	if openAlerts < 0 {
		return fmt.Errorf("open alert count is invalid: %w", ErrInvalid)
	}
	if openAlerts > 0 || pass_window.State == "rolling_back" {
		return fmt.Errorf("pass_window still has unresolved safety work: %w", ErrConflict)
	}
	return nil
}
