package console

import "time"

type Role string

const (
	RoleIncidentCommander Role = "incident_commander"
	RoleStationOperator   Role = "station_operator"
	RoleReviewer          Role = "reviewer"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	RealName string `json:"realName"`
	Phone    string `json:"phone"`
	Role     Role   `json:"role"`
	Status   int    `json:"status"`
}

type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type OrbitalStation struct {
	ID               string  `json:"id"`
	Title            string  `json:"title"`
	StationClass     int     `json:"stationClass"`
	CommissionedOn   *string `json:"commissionedOn"`
	SerialNumber     string  `json:"serialNumber"`
	ObservatoryCode  string  `json:"tracking_siteCode"`
	OrbitalZone      string  `json:"orbitalZone"`
	Manufacturer     string  `json:"manufacturer"`
	EmergencyContact string  `json:"emergencyContact"`
	IntegrityStatus  int     `json:"integrityStatus"`
	Status           int     `json:"status"`
}

type StationOperator struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	SpecialtyLevel int       `json:"specialtyLevel"`
	Phone          string    `json:"phone"`
	Skills         string    `json:"skills"`
	Status         int       `json:"status"`
	CreateTime     time.Time `json:"createTime"`
}

type MitigationProcedure struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	RiskBudget      float64 `json:"riskBudget"`
	DurationMinutes int     `json:"durationMinutes"`
	Status          int     `json:"status"`
}

type ClearanceOrder struct {
	ID                      string     `json:"id"`
	ClearanceOrderNo        string     `json:"clearanceOrderNo"`
	OrbitalStationID        string     `json:"orbital_stationId"`
	OrbitalStationTitle     string     `json:"orbital_stationTitle"`
	AirspaceProfileID       string     `json:"mitigation_procedureId"`
	MitigationProcedureName string     `json:"mitigation_procedureName"`
	StationOperatorID       *string    `json:"station_operatorId"`
	StationOperatorName     string     `json:"station_operatorName"`
	ScheduledAt             *time.Time `json:"scheduledAt"`
	Status                  int        `json:"status"`
	Remark                  string     `json:"remark"`
	Version                 int64      `json:"version"`
}

type RangingReport struct {
	ID                  string    `json:"id"`
	OrbitalStationID    string    `json:"orbitalStationId"`
	OrbitalStationTitle string    `json:"orbitalStationTitle"`
	PacketLossPercent   *float64  `json:"packetLossPercent"`
	WaterTemperatureC   *float64  `json:"waterTemperatureC"`
	SignalNoiseDB       *float64  `json:"signalNoiseDb"`
	ClockDriftPPM       *float64  `json:"clockDriftPpm"`
	CorruptionIndex     *float64  `json:"corruptionIndex"`
	Remark              string    `json:"remark"`
	RecordedAt          time.Time `json:"recordedAt"`
}

type Log struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Operation  string    `json:"operation"`
	Method     string    `json:"method"`
	IP         string    `json:"ip"`
	CreateTime time.Time `json:"createTime"`
}

type Page[T any] struct {
	Records []T `json:"records"`
	Total   int `json:"total"`
	Current int `json:"current"`
	Size    int `json:"size"`
}

type DashboardStats struct {
	OrbitalStationCount      int `json:"orbital_stationCount"`
	StationOperatorCount     int `json:"station_operatorCount"`
	PendingClearanceOrders   int `json:"pendingClearanceOrders"`
	CompletedClearanceOrders int `json:"completedClearanceOrders"`
}
