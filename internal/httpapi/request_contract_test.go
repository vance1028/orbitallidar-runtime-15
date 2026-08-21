package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"orbital-lidar-control/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.ConjunctionJobInput
	decodeContractJSON(t, `{"pass_window_id":"pass_window-1","orbital_station_id":"orbital_station-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.PassWindowID != "pass_window-1" || task.OrbitalStationID != "orbital_station-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var orbital_window orbital_windowRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-orbital_station","capacity":2,"conjunction_job_ids":["task-1"]}`, &orbital_window)
	if orbital_window.Code != "ROUND-1" || orbital_window.Method != "evening-orbital_station" || orbital_window.Capacity != 2 || len(orbital_window.ConjunctionJobIDs) != 1 {
		t.Fatalf("orbital_window input = %+v", orbital_window)
	}

	var ranging_report repository.RangingReportInput
	decodeContractJSON(t, `{"conjunction_job_id":"task-1","orbital_window_id":"round-1","recorded_by":"installationOperator-1","risk_score":2.5,"scale":"orbital_station-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &ranging_report)
	if ranging_report.ConjunctionJobID != "task-1" || ranging_report.OrbitalWindowID != "round-1" || ranging_report.RecorderID != "installationOperator-1" || ranging_report.ObservedAt.IsZero() {
		t.Fatalf("ranging_report input = %+v", ranging_report)
	}

	var safety_alert repository.ConjunctionIncidentInput
	decodeContractJSON(t, `{"conjunction_job_id":"task-1","kind":"repeat_orbital_station","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &safety_alert)
	if safety_alert.ConjunctionJobID != "task-1" || safety_alert.Kind != "repeat_orbital_station" || safety_alert.DueAt.IsZero() {
		t.Fatalf("safety_alert input = %+v", safety_alert)
	}

	if ranging_report.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", ranging_report.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
