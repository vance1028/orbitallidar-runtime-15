package airspace

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

type Store struct {
	mu                        sync.Mutex
	laser_ranger_calibrations map[string]LaserRangerCalibration
	stations                  map[string]Station
	pass_windows              map[string]PassWindow
	callbacks                 map[string]Callback
	idempotency               map[string][]byte
	sessions                  map[string]Session
	events                    []Event
}

func NewStore() *Store {
	return &Store{
		laser_ranger_calibrations: make(map[string]LaserRangerCalibration),
		stations:                  make(map[string]Station),
		pass_windows:              make(map[string]PassWindow),
		callbacks:                 make(map[string]Callback),
		idempotency:               make(map[string][]byte),
		sessions:                  make(map[string]Session),
	}
}

func (s *Store) PutLaserRangerCalibration(laser_ranger_calibration LaserRangerCalibration) error {
	if laser_ranger_calibration.ID == "" || laser_ranger_calibration.TenantID == "" {
		return fmt.Errorf("laser_ranger_calibration identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.laser_ranger_calibrations[laser_ranger_calibration.ID] = CloneLaserRangerCalibration(laser_ranger_calibration)
	return nil
}

func (s *Store) LaserRangerCalibration(id string) (LaserRangerCalibration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	laser_ranger_calibration, ok := s.laser_ranger_calibrations[id]
	return CloneLaserRangerCalibration(laser_ranger_calibration), ok
}

func (s *Store) PutStation(station Station) error {
	if station.ID == "" || station.TenantID == "" {
		return fmt.Errorf("station identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stations[station.ID] = station
	return nil
}

func (s *Store) Station(id string) (Station, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	station, ok := s.stations[id]
	return station, ok
}

func (s *Store) PutPassWindow(pass_window PassWindow) error {
	if pass_window.ID == "" || pass_window.TenantID == "" {
		return fmt.Errorf("pass_window identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pass_windows[pass_window.ID] = ClonePassWindow(pass_window)
	return nil
}

func (s *Store) PassWindow(id string) (PassWindow, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pass_window, ok := s.pass_windows[id]
	return ClonePassWindow(pass_window), ok
}

func (s *Store) UpdatePassWindow(id string, expected int64, update func(*PassWindow) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pass_window, ok := s.pass_windows[id]
	if !ok {
		return fmt.Errorf("pass_window not found: %w", ErrConflict)
	}
	if pass_window.Version != expected {
		return fmt.Errorf("pass_window version changed: %w", ErrConflict)
	}
	if err := update(&pass_window); err != nil {
		return err
	}
	pass_window.Version++
	s.pass_windows[id] = ClonePassWindow(pass_window)
	return nil
}

func (s *Store) RecordCallback(callback Callback) (bool, error) {
	key, err := CallbackKey(callback)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.callbacks[key]; exists {
		return false, nil
	}
	s.callbacks[key] = callback
	return true, nil
}

func (s *Store) SaveIdempotent(key string, body []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.idempotency[key]; exists {
		return false
	}
	s.idempotency[key] = append([]byte(nil), body...)
	return true
}

func (s *Store) Idempotent(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.idempotency[key]
	return append([]byte(nil), value...), ok
}

func (s *Store) PutSession(session Session) error {
	if session.Token == "" || session.TenantID == "" || session.UserID == "" {
		return fmt.Errorf("session identity is missing: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.Token] = session
	return nil
}

func (s *Store) Session(token string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	return session, ok
}

func (s *Store) RevokeSession(token string, at time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	if !ok || session.RevokedAt != nil {
		return false
	}
	session.RevokedAt = &at
	s.sessions[token] = session
	return true
}

func (s *Store) AppendEvent(event Event) error {
	if event.TenantID == "" || event.RequestID == "" || event.ObjectID == "" || event.Action == "" {
		return fmt.Errorf("audit correlation is incomplete: %w", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return nil
}

func (s *Store) QueryStations(query Query) Page[Station] {
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := make([]Station, 0)
	for _, station := range s.stations {
		if station.TenantID != query.TenantID || query.Class != "" && station.Class != query.Class {
			continue
		}
		filtered = append(filtered, station)
	}
	slices.SortFunc(filtered, func(left, right Station) int { return compareString(left.ID, right.ID) })
	total := len(filtered)
	start := min(max(query.Offset, 0), total)
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	end := min(start+limit, total)
	return Page[Station]{Items: CloneStations(filtered[start:end]), Total: total}
}

func compareString(left, right string) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}
