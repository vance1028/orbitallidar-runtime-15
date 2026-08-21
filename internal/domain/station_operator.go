package domain

import (
	"fmt"
	"strings"
)

type StationOperatorRole string

const (
	RoleOrbitalStationOperator StationOperatorRole = "orbital_station_operator"
	RoleInstallationOperator   StationOperatorRole = "ranging_report_station_operator"
	RoleQualityReviewer        StationOperatorRole = "quality_reviewer"
	RoleSafetySupervisor       StationOperatorRole = "safety_supervisor"
)

type StationOperator struct {
	ID   string              `json:"id"`
	Name string              `json:"name"`
	Role StationOperatorRole `json:"role"`
}

func (o StationOperator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("station_operator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleOrbitalStationOperator, RoleInstallationOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown station_operator role: %w", ErrConflict)
	}
}

func (o StationOperator) CanRecordRangingReport() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleInstallationOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o StationOperator) Can(action string) bool {
	switch action {
	case "complete", "activation":
		return o.Role == RoleOrbitalStationOperator || o.Role == RoleSafetySupervisor
	case "record_ranging_report":
		return o.Role == RoleInstallationOperator || o.Role == RoleSafetySupervisor
	case "review_ranging_report":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_pass_window", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
