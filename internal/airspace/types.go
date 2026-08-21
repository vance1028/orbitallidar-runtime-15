package airspace

import (
	"errors"
	"time"
)

var (
	ErrConflict     = errors.New("airspace conflict")
	ErrUnauthorized = errors.New("airspace unauthorized")
	ErrUnavailable  = errors.New("airspace unavailable")
	ErrInvalid      = errors.New("airspace invalid")
)

type LaserRangerCalibration struct {
	ID             string
	TenantID       string
	Version        string
	Digest         string
	StationClasses []string
	Labels         map[string]string
	Signed         bool
}

type Station struct {
	ID              string
	TenantID        string
	Class           string
	CurrentVersion  string
	PreviousVersion string
	Generation      int64
	Quarantined     bool
}

type PassWindow struct {
	ID                       string
	TenantID                 string
	LaserRangerCalibrationID string
	State                    string
	RequiredHealthy          int
	Healthy                  int
	Failed                   int
	StationIDs               []string
	ApprovedDigest           string
	Version                  int64
}

type Callback struct {
	TenantID                 string
	StationID                string
	LaserRangerCalibrationID string
	EventID                  string
	Status                   string
	At                       time.Time
}

type Session struct {
	Token     string
	TenantID  string
	UserID    string
	Role      string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type Event struct {
	TenantID  string
	RequestID string
	ObjectID  string
	Action    string
	Digest    string
	At        time.Time
}

type Query struct {
	TenantID string
	State    string
	Class    string
	Limit    int
	Offset   int
}

type Page[T any] struct {
	Items []T
	Total int
}
