package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"orbital-lidar-control/internal/console"
	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

type API struct {
	service      *service.Service
	ready        func(context.Context) error
	consoleStore *console.Store
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) WithConsole(store *console.Store) *API {
	a.consoleStore = store
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/cases", a.createPassWindow)
	mux.HandleFunc("POST /v1/cases/{id}/schedule", a.schedulePassWindow)
	mux.HandleFunc("POST /v1/cases/{id}/activate", a.activatePassWindow)
	mux.HandleFunc("POST /v1/cases/{id}/close", a.closePassWindow)
	mux.HandleFunc("GET /v1/cases/{id}/progress", a.pass_windowProgress)
	mux.HandleFunc("GET /v1/cases", a.listPassWindows)
	mux.HandleFunc("GET /v1/cases/{id}/orbital_stations", a.listPassWindowOrbitalStations)
	mux.HandleFunc("GET /v1/cases/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/station_operators", a.createStationOperator)
	mux.HandleFunc("GET /v1/station_operators", a.listStationOperators)
	mux.HandleFunc("POST /v1/station_operators/{id}/rename", a.renameStationOperator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/conjunction_jobs", a.createConjunctionJob)
	mux.HandleFunc("POST /v1/conjunction_jobs/{id}/complete", a.completeConjunctionJob)
	mux.HandleFunc("POST /v1/conjunction_jobs/{id}/activation", a.transferConjunctionJob)
	mux.HandleFunc("POST /v1/conjunction_jobs/{id}/accept", a.acceptConjunctionJob)
	mux.HandleFunc("POST /v1/conjunction_jobs/{id}/archive", a.archiveConjunctionJob)
	mux.HandleFunc("GET /v1/conjunction_jobs", a.listConjunctionJobs)
	mux.HandleFunc("POST /v1/orbital_windows", a.createOrbitalWindow)
	mux.HandleFunc("POST /v1/orbital_windows/{id}/start", a.startOrbitalWindow)
	mux.HandleFunc("POST /v1/orbital_windows/{id}/complete", a.completeOrbitalWindow)
	mux.HandleFunc("POST /v1/orbital_windows/{id}/cancel", a.cancelOrbitalWindow)
	mux.HandleFunc("POST /v1/ranging_report", a.submitRangingReport)
	mux.HandleFunc("POST /v1/ranging_report/{id}/review", a.reviewRangingReport)
	mux.HandleFunc("POST /v1/conjunction_incidents", a.openConjunctionIncident)
	mux.HandleFunc("POST /v1/conjunction_incidents/{id}/start", a.startConjunctionIncident)
	mux.HandleFunc("POST /v1/conjunction_incidents/{id}/close", a.closeConjunctionIncident)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	if a.consoleStore != nil {
		a.registerConsoleRoutes(mux)
	}
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type pass_windowRequest struct {
	Code            string                           `json:"code"`
	Name            string                           `json:"name"`
	Timezone        string                           `json:"timezone"`
	StartsAt        time.Time                        `json:"starts_at"`
	EndsAt          time.Time                        `json:"ends_at"`
	CreatedBy       string                           `json:"created_by"`
	OrbitalStations []repository.OrbitalStationInput `json:"orbital_stations"`
}

func (a *API) createPassWindow(w http.ResponseWriter, r *http.Request) {
	var in pass_windowRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreatePassWindow(r.Context(), meta(r), service.CreatePassWindowRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, OrbitalStations: in.OrbitalStations})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) schedulePassWindow(w http.ResponseWriter, r *http.Request) {
	a.advancePassWindow(w, r, domain.PassWindowScheduled)
}
func (a *API) activatePassWindow(w http.ResponseWriter, r *http.Request) {
	a.advancePassWindow(w, r, domain.PassWindowActive)
}
func (a *API) closePassWindow(w http.ResponseWriter, r *http.Request) {
	a.advancePassWindow(w, r, domain.PassWindowClosed)
}

func (a *API) advancePassWindow(w http.ResponseWriter, r *http.Request, next domain.PassWindowStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.PassWindowScheduled:
		err = a.service.SchedulePassWindow(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PassWindowActive:
		err = a.service.ActivatePassWindow(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PassWindowClosed:
		err = a.service.ClosePassWindow(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createConjunctionJob(w http.ResponseWriter, r *http.Request) {
	var in repository.ConjunctionJobInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateConjunctionJob(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeConjunctionJob(w http.ResponseWriter, r *http.Request) {
	a.moveConjunctionJob(w, r, domain.ConjunctionJobCompleted)
}

func (a *API) archiveConjunctionJob(w http.ResponseWriter, r *http.Request) {
	a.moveConjunctionJob(w, r, domain.ConjunctionJobArchived)
}

func (a *API) moveConjunctionJob(w http.ResponseWriter, r *http.Request, next domain.ConjunctionJobStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.ConjunctionJobCompleted {
		err = a.service.CompleteConjunctionJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveConjunctionJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) transferConjunctionJob(w http.ResponseWriter, r *http.Request) {
	a.activation(w, r, domain.ConjunctionJobActivationPending)
}

func (a *API) acceptConjunctionJob(w http.ResponseWriter, r *http.Request) {
	a.activation(w, r, domain.ConjunctionJobAccepted)
}

type activationRequest struct {
	From       *string   `json:"from_operator"`
	To         string    `json:"to_operator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) activation(w http.ResponseWriter, r *http.Request, next domain.ConjunctionJobStatus) {
	var in activationRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.ActivationInput{ConjunctionJobID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.ConjunctionJobActivationPending {
		err = a.service.ActivationChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listConjunctionJobs(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListConjunctionJobs(r.Context(), offset, limit, r.URL.Query().Get("pass_window_id"), domain.ConjunctionJobStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type orbital_windowRequest struct {
	repository.OrbitalWindowInput
	ConjunctionJobIDs []string `json:"conjunction_job_ids"`
}

func (a *API) createOrbitalWindow(w http.ResponseWriter, r *http.Request) {
	var in orbital_windowRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateOrbitalWindow(r.Context(), meta(r), in.OrbitalWindowInput, append([]string(nil), in.ConjunctionJobIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitRangingReport(w http.ResponseWriter, r *http.Request) {
	var in repository.RangingReportInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitRangingReport(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	ConjunctionJobID      string `json:"conjunction_job_id"`
	Accepted              bool   `json:"accepted"`
	RangingReportVersion  int64  `json:"ranging_report_version"`
	ConjunctionJobVersion int64  `json:"task_version"`
}

func (a *API) reviewRangingReport(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewRangingReport(r.Context(), meta(r), r.PathValue("id"), in.ConjunctionJobID, in.Accepted, in.RangingReportVersion, in.ConjunctionJobVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	station_operator := strings.TrimSpace(r.Header.Get("X-StationOperator-ID"))
	var station_operatorID *string
	if _, err := uuid.Parse(station_operator); err == nil {
		station_operatorID = &station_operator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), StationOperatorID: station_operatorID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
