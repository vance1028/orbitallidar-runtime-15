package domain

import "testing"

func TestRangingReportRecordingRequiresInstallationOperatorRole(t *testing.T) {
	tests := []struct {
		role    StationOperatorRole
		allowed bool
	}{
		{role: RoleOrbitalStationOperator, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleInstallationOperator, allowed: true},
		{role: RoleSafetySupervisor, allowed: true},
	}
	for _, test := range tests {
		station_operator := StationOperator{ID: "station_operator", Name: "StationOperator", Role: test.role}
		if actual := station_operator.CanRecordRangingReport(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
