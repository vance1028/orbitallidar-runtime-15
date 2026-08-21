package repository

import (
	"context"
	"time"

	"orbital-lidar-control/internal/domain"
)

type Page struct {
	Items  []domain.ConjunctionJob `json:"items"`
	Total  int                     `json:"total"`
	Offset int                     `json:"offset"`
	Limit  int                     `json:"limit"`
}

type OrbitalStationInput struct {
	PassWindowID      string `json:"pass_window_id"`
	Code              string `json:"code"`
	AirspaceLane      string `json:"airspace_lane"`
	RequiredSuccesses int    `json:"required_successes"`
}

type ConjunctionJobInput struct {
	PassWindowID     string    `json:"pass_window_id"`
	OrbitalStationID string    `json:"orbital_station_id"`
	TaskCode         string    `json:"task_code"`
	ExpiresAt        time.Time `json:"expires_at"`
}

type ActivationInput struct {
	ConjunctionJobID string
	From             *string
	To               string
	Location         string
	RecordedAt       time.Time
	Note             string
}

type OrbitalWindowInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type RangingReportInput struct {
	ConjunctionJobID string    `json:"conjunction_job_id"`
	OrbitalWindowID  string    `json:"orbital_window_id"`
	RecorderID       string    `json:"recorded_by"`
	RiskScore        float64   `json:"risk_score"`
	Scale            string    `json:"scale"`
	AlertThreshold   float64   `json:"alert_threshold"`
	ObservedAt       time.Time `json:"observed_at"`
}

type ConjunctionIncidentInput struct {
	ConjunctionJobID string    `json:"conjunction_job_id"`
	Kind             string    `json:"kind"`
	Reason           string    `json:"reason"`
	DueAt            time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID         string
	StationOperatorID *string
	ObjectType        string
	ObjectID          string
	Action            string
	Outcome           string
	Detail            []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreatePassWindow(context.Context, *domain.PassWindow) error
	GetPassWindow(context.Context, string) (domain.PassWindow, error)
	AdvancePassWindow(context.Context, string, domain.PassWindowStatus, int64) error
	CreateOrbitalStation(context.Context, OrbitalStationInput) (string, error)
	CreateConjunctionJob(context.Context, ConjunctionJobInput) (domain.ConjunctionJob, error)
	GetConjunctionJob(context.Context, string) (domain.ConjunctionJob, error)
	MoveConjunctionJob(context.Context, string, domain.ConjunctionJobStatus, int64, time.Time) error
	RecordActivation(context.Context, ActivationInput) error
	CreateOrbitalWindow(context.Context, OrbitalWindowInput) (string, error)
	AttachConjunctionJobs(context.Context, string, []string) error
	CreateRangingReport(context.Context, RangingReportInput) (string, error)
	ReviewRangingReportRecord(context.Context, string, bool, int64, time.Time) error
	CreateConjunctionIncident(context.Context, ConjunctionIncidentInput) (string, error)
	ListConjunctionJobs(context.Context, int, int, string, domain.ConjunctionJobStatus) (Page, error)
	DueConjunctionIncidents(context.Context, time.Time, int) ([]ConjunctionIncidentInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
