package domain

type Permission string

const (
	PermissionPassWindowWrite          Permission = "pass_window:write"
	PermissionConjunctionJobComplete   Permission = "conjunction_job:complete"
	PermissionRangingReportRecord      Permission = "ranging_report:record"
	PermissionRangingReportReview      Permission = "ranging_report:review"
	PermissionConjunctionIncidentClose Permission = "conjunction_incident:close"
)

func (o StationOperator) Permissions() []Permission {
	switch o.Role {
	case RoleOrbitalStationOperator:
		return []Permission{PermissionConjunctionJobComplete}
	case RoleInstallationOperator:
		return []Permission{PermissionRangingReportRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionRangingReportReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionPassWindowWrite, PermissionConjunctionJobComplete, PermissionRangingReportRecord, PermissionRangingReportReview, PermissionConjunctionIncidentClose}
	default:
		return nil
	}
}

func (o StationOperator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
