package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/httpapi"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, station_operatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if station_operatorID != "" {
		req.Header.Set("X-StationOperator-ID", station_operatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createStationOperatorHTTP(t *testing.T, handler http.Handler, name string, role domain.StationOperatorRole) domain.StationOperator {
	t.Helper()
	var station_operator domain.StationOperator
	apiRequest(t, handler, http.MethodPost, "/v1/station_operators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &station_operator)
	if station_operator.ID == "" || station_operator.Role != role {
		t.Fatalf("station_operator=%+v", station_operator)
	}
	return station_operator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createStationOperatorHTTP(t, handler, "OrbitalStationOperator Lin", domain.RoleOrbitalStationOperator)
	installationOperator := createStationOperatorHTTP(t, handler, "InstallationOperator Zhao", domain.RoleInstallationOperator)
	reviewer := createStationOperatorHTTP(t, handler, "Safety Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/station_operators/"+field.ID+"/rename", map[string]any{"name": "Senior OrbitalStationOperator Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/station_operators?role=orbital_station_operator", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"orbital_stations": []map[string]any{{"code": "MANAGED_DEVICE-01", "airspace_lane": "A-101", "required_successes": 2}},
	}
	var pass_window service.CreatePassWindowResponse
	apiRequest(t, handler, http.MethodPost, "/v1/cases", request, field.ID, http.StatusCreated, &pass_window)
	if pass_window.PassWindow.ID == "" || len(pass_window.OrbitalStationIDs) != 1 {
		t.Fatalf("pass_window=%+v", pass_window)
	}
	pass_windowID, orbital_stationID := pass_window.PassWindow.ID, pass_window.OrbitalStationIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/cases?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+pass_windowID+"/orbital_stations", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+pass_windowID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+pass_windowID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"pass_window_id": pass_windowID, "orbital_station_id": orbital_stationID, "station_operator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createConjunctionJob := func(code string) domain.ConjunctionJob {
		var task domain.ConjunctionJob
		apiRequest(t, handler, http.MethodPost, "/v1/conjunction_jobs", map[string]any{
			"pass_window_id": pass_windowID, "orbital_station_id": orbital_stationID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/conjunction_jobs/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/conjunction_jobs/"+task.ID+"/activation", map[string]any{
			"to_operator": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/conjunction_jobs/"+task.ID+"/accept", map[string]any{
			"from_operator": field.ID, "to_operator": installationOperator.ID, "location": "East orbital_station station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, installationOperator.ID, http.StatusOK, nil)
		return task
	}

	first := createConjunctionJob("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/conjunction_jobs?pass_window_id="+pass_windowID+"&status=accepted", nil, "", http.StatusOK, nil)
	var orbital_window map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/orbital_windows", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-orbital_station", "capacity": 1, "conjunction_job_ids": []string{first.ID},
	}, installationOperator.ID, http.StatusCreated, &orbital_window)
	orbital_windowID := orbital_window["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/orbital_windows/"+orbital_windowID+"/start?version=1", nil, installationOperator.ID, http.StatusOK, nil)
	var ranging_report map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/ranging_report", map[string]any{
		"conjunction_job_id": first.ID, "orbital_window_id": orbital_windowID, "recorded_by": installationOperator.ID,
		"risk_score": 3.5, "scale": "orbital_station-risk", "alert_threshold": 5.0, "observed_at": now,
	}, installationOperator.ID, http.StatusCreated, &ranging_report)
	apiRequest(t, handler, http.MethodPost, "/v1/ranging_report/"+ranging_report["id"]+"/review", map[string]any{
		"conjunction_job_id": first.ID, "accepted": true, "ranging_report_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/orbital_windows/"+orbital_windowID+"/complete?version=2", nil, installationOperator.ID, http.StatusOK, nil)

	var safety_alert map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/conjunction_incidents", map[string]any{
		"conjunction_job_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &safety_alert)
	apiRequest(t, handler, http.MethodPost, "/v1/conjunction_incidents/"+safety_alert["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/conjunction_incidents/"+safety_alert["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/conjunction_jobs/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createConjunctionJob("HTTP-TASK-02")
	var cancelOrbitalWindow map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/orbital_windows", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-orbital_station", "capacity": 1, "conjunction_job_ids": []string{second.ID},
	}, installationOperator.ID, http.StatusCreated, &cancelOrbitalWindow)
	apiRequest(t, handler, http.MethodPost, "/v1/orbital_windows/"+cancelOrbitalWindow["id"]+"/cancel?version=1", nil, installationOperator.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM conjunction_jobs WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ConjunctionJobAccepted) {
		t.Fatalf("cancelled orbital_window left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_installs FROM orbital_stations WHERE id=$1`, orbital_stationID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("orbital_station completed_installs=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+pass_windowID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+pass_windowID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/orbital_station_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+pass_windowID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
