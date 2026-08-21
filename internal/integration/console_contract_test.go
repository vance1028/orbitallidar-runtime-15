package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"orbital-lidar-control/internal/console"
	"orbital-lidar-control/internal/httpapi"
	"orbital-lidar-control/internal/repository"
	"orbital-lidar-control/internal/service"
)

type consoleResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func performConsoleRequest(t *testing.T, handler http.Handler, token, method, path string, body any) (*httptest.ResponseRecorder, consoleResponse) {
	t.Helper()
	var payload *bytes.Reader
	if body == nil {
		payload = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		payload = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, payload)
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var envelope consoleResponse
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("%s %s response is not JSON: %s", method, path, response.Body.String())
	}
	return response, envelope
}

func consoleRequest(t *testing.T, handler http.Handler, token, method, path string, body any, target any) {
	t.Helper()
	response, envelope := performConsoleRequest(t, handler, token, method, path, body)
	if response.Code != http.StatusOK || envelope.Code != 200 || envelope.Message != "success" {
		t.Fatalf("%s %s status=%d response=%+v", method, path, response.Code, envelope)
	}
	if target != nil && len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, target); err != nil {
			t.Fatal(err)
		}
	}
}

func loginConsole(t *testing.T, handler http.Handler, username, password string) (string, console.User) {
	t.Helper()
	var login struct {
		Token     string       `json:"token"`
		ExpiresAt time.Time    `json:"expiresAt"`
		User      console.User `json:"user"`
	}
	consoleRequest(t, handler, "", http.MethodPost, "/api/auth/login", map[string]any{"username": username, "password": password}, &login)
	if login.Token == "" || !login.ExpiresAt.After(time.Now()) {
		t.Fatalf("login=%+v", login)
	}
	return login.Token, login.User
}

func TestLoginSessionLifecycleAndRoleAuthorization(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	store := console.NewStore(pool)
	handler := httpapi.New(service.New(repository.NewPostgres(pool)), pool.Ping).WithConsole(store).Handler()

	response, _ := performConsoleRequest(t, handler, "", http.MethodGet, "/api/auth/info", nil)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous info status=%d", response.Code)
	}

	operatorToken, operator := loginConsole(t, handler, "operator", "repair123")
	if operator.Role != console.RoleStationOperator {
		t.Fatalf("operator role=%s", operator.Role)
	}
	response, _ = performConsoleRequest(t, handler, operatorToken, http.MethodPost, "/api/orbital_station", console.OrbitalStation{Title: "unauthorized station", StationClass: 1, IntegrityStatus: 1, Status: 1})
	if response.Code != http.StatusForbidden {
		t.Fatalf("station_operator create orbital_station status=%d", response.Code)
	}

	adminToken, admin := loginConsole(t, handler, "admin", "admin123")
	if admin.Role != console.RoleIncidentCommander {
		t.Fatalf("admin role=%s", admin.Role)
	}
	var info console.User
	consoleRequest(t, handler, adminToken, http.MethodGet, "/api/auth/info", nil, &info)
	if info.ID != admin.ID {
		t.Fatalf("session user=%+v login user=%+v", info, admin)
	}
	consoleRequest(t, handler, adminToken, http.MethodPost, "/api/auth/logout", nil, nil)
	response, _ = performConsoleRequest(t, handler, adminToken, http.MethodGet, "/api/auth/info", nil)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session status=%d", response.Code)
	}

	reviewToken, _ := loginConsole(t, handler, "reviewer", "review123")
	if _, err := pool.Exec(ctx, `UPDATE console_sessions SET created_at=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE user_id=(SELECT id FROM console_users WHERE username='reviewer')`); err != nil {
		t.Fatal(err)
	}
	response, _ = performConsoleRequest(t, handler, reviewToken, http.MethodGet, "/api/auth/info", nil)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expired session status=%d", response.Code)
	}
}

func TestAuthenticatedOrbitalWorkflowUsesPostgreSQL(t *testing.T) {
	pool, _ := openDatabase(t)
	defer pool.Close()
	store := console.NewStore(pool)
	handler := httpapi.New(service.New(repository.NewPostgres(pool)), pool.Ping).WithConsole(store).Handler()
	token, _ := loginConsole(t, handler, "admin", "admin123")

	orbital_station := console.OrbitalStation{Title: "contract laser_ranger station", StationClass: 1, SerialNumber: "ASH-TEST-001", ObservatoryCode: "OBS-T", OrbitalZone: "debris-T", IntegrityStatus: 1, Status: 1}
	consoleRequest(t, handler, token, http.MethodPost, "/api/orbital_station", orbital_station, &orbital_station)
	if orbital_station.ID == "" {
		t.Fatal("orbital_station id is empty")
	}

	station_operator := console.StationOperator{Name: "contract pass operator", SpecialtyLevel: 2, Phone: "13800139999", Skills: "laser_ranger recovery", Status: 1}
	consoleRequest(t, handler, token, http.MethodPost, "/api/station_operator", station_operator, &station_operator)
	mitigation_procedure := console.MitigationProcedure{Name: "clock drift calibration", Description: "validate recovered orbital clock", RiskBudget: 35, DurationMinutes: 30, Status: 1}
	consoleRequest(t, handler, token, http.MethodPost, "/api/mitigation_procedure", mitigation_procedure, &mitigation_procedure)

	scheduledAt := time.Now().UTC().Add(time.Hour).Format("2006-01-02 15:04:05")
	var clearanceOrder console.ClearanceOrder
	consoleRequest(t, handler, token, http.MethodPost, "/api/clearance_order", map[string]any{
		"orbital_stationId": orbital_station.ID, "mitigation_procedureId": mitigation_procedure.ID, "station_operatorId": station_operator.ID,
		"scheduledAt": scheduledAt, "remark": "接口测试",
	}, &clearanceOrder)
	if clearanceOrder.ID == "" || clearanceOrder.Status != 0 {
		t.Fatalf("clearance order=%+v", clearanceOrder)
	}
	consoleRequest(t, handler, token, http.MethodPut, "/api/clearance_order/status", map[string]any{"id": clearanceOrder.ID, "status": 1}, nil)

	packetLoss, temperature, corruption := 0.2, 2.5, 0.1
	record := console.RangingReport{OrbitalStationID: orbital_station.ID, PacketLossPercent: &packetLoss, WaterTemperatureC: &temperature, CorruptionIndex: &corruption, Remark: "recovered tile stable"}
	consoleRequest(t, handler, token, http.MethodPost, "/api/ranging_report", record, &record)
	if record.ID == "" {
		t.Fatal("condition record id is empty")
	}

	var page console.Page[console.ClearanceOrder]
	consoleRequest(t, handler, token, http.MethodGet, "/api/clearance_order/page?current=1&size=20", nil, &page)
	if page.Total < 1 {
		t.Fatalf("clearance order page=%+v", page)
	}
	var stats console.DashboardStats
	consoleRequest(t, handler, token, http.MethodGet, "/api/dashboard/stats", nil, &stats)
	if stats.OrbitalStationCount < 1 || stats.StationOperatorCount < 1 || stats.PendingClearanceOrders < 1 {
		t.Fatalf("stats=%+v", stats)
	}
}
