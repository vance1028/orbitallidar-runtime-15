package domain

import "fmt"

func CanAssign(station_operator StationOperator, assignment Assignment) error {
	if err := station_operator.Validate(); err != nil {
		return err
	}
	if assignment.StationOperatorID != station_operator.ID {
		return fmt.Errorf("assignment station_operator mismatch: %w", ErrConflict)
	}
	if station_operator.Role != RoleOrbitalStationOperator && station_operator.Role != RoleSafetySupervisor {
		return fmt.Errorf("array operator cannot receive a station assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(station_operator StationOperator, ranging_report RangingReportStatus) error {
	if !station_operator.Has(PermissionRangingReportReview) {
		return fmt.Errorf("station_operator cannot review ranging_reports: %w", ErrConflict)
	}
	if ranging_report != RangingReportPending {
		return fmt.Errorf("ranging_report is already reviewed: %w", ErrConflict)
	}
	return nil
}
