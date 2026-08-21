package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID         string
	StationOperatorID *string
}

type CreatePassWindowRequest struct {
	Code            string
	Name            string
	Timezone        string
	StartsAt        time.Time
	EndsAt          time.Time
	CreatedBy       string
	OrbitalStations []repository.OrbitalStationInput
}

type CreatePassWindowResponse struct {
	PassWindow        domain.PassWindow `json:"pass_window"`
	OrbitalStationIDs []string          `json:"orbital_station_ids"`
}

func (s *Service) CreatePassWindow(ctx context.Context, meta RequestMeta, in CreatePassWindowRequest) (CreatePassWindowResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.OrbitalStations) == 0 {
		return CreatePassWindowResponse{}, fmt.Errorf("code, name, creator and orbital_stations are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreatePassWindowResponse{}, err
	}
	if err := validateCode(in.Name, "pass_window name"); err != nil {
		return CreatePassWindowResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreatePassWindowResponse{}, fmt.Errorf("invalid pass_window timezone: %w", domain.ErrConflict)
	}
	seenOrbitalStations := make(map[string]struct{}, len(in.OrbitalStations))
	for _, orbital_station := range in.OrbitalStations {
		if err := (domain.OrbitalStation{Code: orbital_station.Code, AirspaceLane: orbital_station.AirspaceLane, RequiredSuccesses: orbital_station.RequiredSuccesses}).Validate(); err != nil {
			return CreatePassWindowResponse{}, err
		}
		if err := domain.ValidateBusinessCode(orbital_station.Code); err != nil {
			return CreatePassWindowResponse{}, err
		}
		if _, exists := seenOrbitalStations[orbital_station.Code]; exists {
			return CreatePassWindowResponse{}, fmt.Errorf("duplicate orbital_station code %s: %w", orbital_station.Code, domain.ErrConflict)
		}
		seenOrbitalStations[orbital_station.Code] = struct{}{}
	}
	pass_window := domain.PassWindow{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.PassWindowDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := pass_window.ValidateWindow(s.now()); err != nil {
		return CreatePassWindowResponse{}, err
	}
	response := CreatePassWindowResponse{PassWindow: pass_window, OrbitalStationIDs: make([]string, 0, len(in.OrbitalStations))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreatePassWindow(ctx, &pass_window); err != nil {
			return err
		}
		for _, orbital_station := range in.OrbitalStations {
			orbital_station.PassWindowID = pass_window.ID
			id, err := tx.CreateOrbitalStation(ctx, orbital_station)
			if err != nil {
				return err
			}
			response.OrbitalStationIDs = append(response.OrbitalStationIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_pass_window", pass_window.ID, "create", "success", nil))
	})
	if err != nil {
		return CreatePassWindowResponse{}, err
	}
	return response, nil
}

func (s *Service) SchedulePassWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePassWindow(ctx, meta, id, domain.PassWindowScheduled, version, "schedule")
}

func (s *Service) ActivatePassWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePassWindow(ctx, meta, id, domain.PassWindowActive, version, "activate")
}

func (s *Service) ClosePassWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePassWindow(ctx, meta, id, domain.PassWindowClosed, version, "close")
}

func (s *Service) advancePassWindow(ctx context.Context, meta RequestMeta, id string, next domain.PassWindowStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		pass_window, err := tx.GetPassWindow(ctx, id)
		if err != nil {
			return err
		}
		if !pass_window.Status.CanMoveTo(next) {
			return fmt.Errorf("pass_window %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvancePassWindow(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_pass_window", id, action, "success", nil))
	})
}

func (s *Service) CreateConjunctionJob(ctx context.Context, meta RequestMeta, in repository.ConjunctionJobInput) (domain.ConjunctionJob, error) {
	request := domain.ConjunctionJobRequest{PassWindowID: in.PassWindowID, OrbitalStationID: in.OrbitalStationID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.ConjunctionJob{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.ConjunctionJob{}, err
	}
	var task domain.ConjunctionJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidatePassWindowOrbitalStation(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidatePassWindowOrbitalStation(ctx, in.PassWindowID, in.OrbitalStationID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateConjunctionJob(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteConjunctionJob(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveConjunctionJob(ctx, meta, id, version, domain.ConjunctionJobCompleted, "complete")
}

func (s *Service) ActivationConjunctionJob(ctx context.Context, meta RequestMeta, in repository.ActivationInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveConjunctionJob(ctx, in.ConjunctionJobID, domain.ConjunctionJobActivationPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordActivation(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_task", in.ConjunctionJobID, "activation", "success", nil))
	})
}

func (s *Service) AcceptConjunctionJob(ctx context.Context, meta RequestMeta, in repository.ActivationInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveConjunctionJob(ctx, in.ConjunctionJobID, domain.ConjunctionJobAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordActivation(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_task", in.ConjunctionJobID, "accept", "success", nil))
	})
}

func (s *Service) CreateOrbitalWindow(ctx context.Context, meta RequestMeta, in repository.OrbitalWindowInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.OrbitalWindow{Code: in.Code, Method: in.Method, Capacity: in.Capacity, ConjunctionJobs: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateOrbitalWindow(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachConjunctionJobs(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_window", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitRangingReport(ctx context.Context, meta RequestMeta, in repository.RangingReportInput) (string, error) {
	if in.ConjunctionJobID == "" || in.OrbitalWindowID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("ranging_report identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateRangingReport(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateRangingReportTarget(context.Context, string, string) error
			GetStationOperator(context.Context, string) (domain.StationOperator, error)
		})
		if !ok {
			return fmt.Errorf("ranging_report target repository unavailable")
		}
		if err := target.ValidateRangingReportTarget(ctx, in.ConjunctionJobID, in.OrbitalWindowID); err != nil {
			return err
		}
		recorder, err := target.GetStationOperator(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordRangingReport() {
			return fmt.Errorf("station_operator role %s cannot record ranging_reports: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateRangingReport(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "ranging_report", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewRangingReport(ctx context.Context, meta RequestMeta, ranging_reportID, taskID string, accepted bool, ranging_reportVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		ranging_report, ok := tx.(interface {
			RangingReportTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("ranging_report query repository unavailable")
		}
		actualConjunctionJobID, err := ranging_report.RangingReportTaskID(ctx, ranging_reportID)
		if err != nil {
			return err
		}
		if actualConjunctionJobID != taskID {
			return fmt.Errorf("ranging_report and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewRangingReportRecord(ctx, ranging_reportID, accepted, ranging_reportVersion, s.now()); err != nil {
			return err
		}
		next := domain.ConjunctionJobVerified
		if !accepted {
			next = domain.ConjunctionJobRejected
		}
		if err := tx.MoveConjunctionJob(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreateConjunctionIncident(ctx, repository.ConjunctionIncidentInput{ConjunctionJobID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "ranging_report", ranging_reportID, "review", "success", nil))
	})
}

func (s *Service) ArchiveConjunctionJob(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveConjunctionJob(ctx, meta, taskID, version, domain.ConjunctionJobArchived, "archive")
}

func (s *Service) ListConjunctionJobs(ctx context.Context, offset, limit int, pass_windowID string, status domain.ConjunctionJobStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListConjunctionJobs(ctx, offset, limit, pass_windowID, status)
}

func (s *Service) DueConjunctionIncidents(ctx context.Context, before time.Time, limit int) ([]repository.ConjunctionIncidentInput, error) {
	return s.repo.DueConjunctionIncidents(ctx, before, limit)
}

func (s *Service) moveConjunctionJob(ctx context.Context, meta RequestMeta, id string, version int64, next domain.ConjunctionJobStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetConjunctionJob(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.ConjunctionJobCompleted {
			pass_window, err := tx.GetPassWindow(ctx, task.PassWindowID)
			if err != nil {
				return err
			}
			if !pass_window.CanExecuteAt(s.now()) {
				return fmt.Errorf("pass_window is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveConjunctionJob(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_station_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, StationOperatorID: meta.StationOperatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
