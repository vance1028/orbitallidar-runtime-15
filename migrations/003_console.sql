CREATE TABLE console_users (
    id uuid PRIMARY KEY,
    username text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    real_name text NOT NULL,
    phone text NOT NULL DEFAULT '',
    role text NOT NULL CHECK (role IN ('incident_commander', 'station_operator', 'reviewer')),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_sessions (
    token_hash text PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES console_users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at)
);

CREATE TABLE console_orbital_stations (
    id uuid PRIMARY KEY,
    title text NOT NULL,
    station_class integer NOT NULL CHECK (station_class IN (1, 2)),
    commissioned_on date,
    serial_number text NOT NULL DEFAULT '',
    tracking_site_code text NOT NULL DEFAULT '',
    orbital_zone text NOT NULL DEFAULT '',
    manufacturer text NOT NULL DEFAULT '',
    emergency_contact text NOT NULL DEFAULT '',
    integrity_status integer NOT NULL DEFAULT 1 CHECK (integrity_status BETWEEN 1 AND 3),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_station_operators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    specialty_level integer NOT NULL CHECK (specialty_level IN (1, 2)),
    phone text NOT NULL DEFAULT '',
    skills text NOT NULL DEFAULT '',
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_airspace_profiles (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    risk_budget numeric(10,2) NOT NULL DEFAULT 0 CHECK (risk_budget >= 0),
    duration_minutes integer NOT NULL DEFAULT 60 CHECK (duration_minutes BETWEEN 1 AND 1440),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_command_orders (
    id uuid PRIMARY KEY,
    clearance_order_no text NOT NULL UNIQUE,
    orbital_station_id uuid NOT NULL REFERENCES console_orbital_stations(id) ON DELETE RESTRICT,
    airspace_profile_id uuid NOT NULL REFERENCES console_airspace_profiles(id) ON DELETE RESTRICT,
    station_operator_id uuid REFERENCES console_station_operators(id) ON DELETE SET NULL,
    scheduled_at timestamptz,
    status integer NOT NULL DEFAULT 0 CHECK (status BETWEEN 0 AND 3),
    remark text NOT NULL DEFAULT '',
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_ranging_reports (
    id uuid PRIMARY KEY,
    orbital_station_id uuid NOT NULL REFERENCES console_orbital_stations(id) ON DELETE RESTRICT,
    packet_loss_percent numeric(5,1),
    water_temperature_c numeric(5,1),
    signal_noise_db numeric(8,1),
    clock_drift_ppm numeric(8,3),
    corruption_index numeric(8,3),
    remark text NOT NULL DEFAULT '',
    recorded_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_logs (
    id uuid PRIMARY KEY,
    username text NOT NULL,
    operation text NOT NULL,
    method text NOT NULL,
    ip text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX console_sessions_user_expiry_idx ON console_sessions(user_id, expires_at) WHERE revoked_at IS NULL;
CREATE INDEX console_orbital_stations_search_idx ON console_orbital_stations(title, serial_number) WHERE deleted_at IS NULL;
CREATE INDEX console_station_operators_search_idx ON console_station_operators(name, phone) WHERE deleted_at IS NULL;
CREATE INDEX console_airspace_profiles_search_idx ON console_airspace_profiles(name) WHERE deleted_at IS NULL;
CREATE INDEX console_command_orders_status_time_idx ON console_command_orders(status, scheduled_at DESC);
CREATE INDEX console_ranging_reports_orbital_station_time_idx ON console_ranging_reports(orbital_station_id, recorded_at DESC);
CREATE INDEX console_logs_time_idx ON console_logs(created_at DESC);

INSERT INTO console_users(id, username, password_hash, real_name, phone, role) VALUES
('10000000-0000-0000-0000-000000000001', 'admin', '$2a$10$.yXjTzrlVGyHtUlJ3DtbXu/BsE8n0891/6TRfIRXfwaT5b8fqT6Iu', 'Regional Incident Commander', '13800138000', 'incident_commander'),
('10000000-0000-0000-0000-000000000002', 'operator', '$2a$10$cLYkgpV5AiyvLDG4AgWHYu7lmGAS7J8vbDB1QMYRBbB4yayIyhZPy', 'Pass Window Operator', '13800138001', 'station_operator'),
('10000000-0000-0000-0000-000000000003', 'reviewer', '$2a$10$1mw/cjufLNttJ2KZ4U/jGeAozEZWGz1XzqWLRjNvvrSqeS/1V6iG2', 'Orbital Quality Reviewer', '13800138002', 'reviewer');

INSERT INTO console_orbital_stations(id, title, station_class, commissioned_on, serial_number, tracking_site_code, orbital_zone, manufacturer, emergency_contact, integrity_status) VALUES
('20000000-0000-0000-0000-000000000001', 'North Crater LaserRanger One', 1, '2024-03-15', 'ASH-0001', 'OBS-01', 'Debris North A', 'Orbital Ranger Works', '+86-10-10000001', 1),
('20000000-0000-0000-0000-000000000002', 'West Apron Sampler Seven', 2, '2024-07-22', 'ASH-0002', 'OBS-02', 'Basin Relay B', 'Ash Remote Sensing Lab', '+86-10-10000002', 2),
('20000000-0000-0000-0000-000000000003', 'East Corridor LaserRanger Three', 1, '2025-01-08', 'ASH-0003', 'OBS-03', 'Slope East C', 'Orbital Ranger Works', '+86-10-10000003', 1);

INSERT INTO console_station_operators(id, name, specialty_level, phone, skills) VALUES
('30000000-0000-0000-0000-000000000001', 'Wang Rui', 2, '13800138011', 'laser_ranger decoding, pass scheduling'),
('30000000-0000-0000-0000-000000000002', 'Liu Qing', 2, '13800138012', 'advisory approval, runway handoff'),
('30000000-0000-0000-0000-000000000003', 'Chen Mo', 1, '13800138013', 'integrity checks, anomaly triage');

INSERT INTO console_airspace_profiles(id, name, description, risk_budget, duration_minutes) VALUES
('40000000-0000-0000-0000-000000000001', 'LaserRanger Clock Calibration', 'Measure and correct clock drift before a pass', 20.00, 60),
('40000000-0000-0000-0000-000000000002', 'Ash Ranger Alignment', 'Apply a bounded alignment correction', 45.00, 120),
('40000000-0000-0000-0000-000000000003', 'Orbital Relay Reconfiguration', 'Switch the redundant ground station ranger relay path', 65.00, 180),
('40000000-0000-0000-0000-000000000004', 'Integrity Isolation Exit', 'Release a station from isolation after quality review', 80.00, 240);

INSERT INTO console_command_orders(id, clearance_order_no, orbital_station_id, airspace_profile_id, station_operator_id, scheduled_at, status, remark) VALUES
('50000000-0000-0000-0000-000000000001', 'CMD-20260819001', '20000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', now() + interval '1 hour', 0, 'Awaiting operator confirmation'),
('50000000-0000-0000-0000-000000000002', 'CMD-20260819002', '20000000-0000-0000-0000-000000000002', '40000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000002', now() + interval '2 hours', 1, 'Approval in progress');

INSERT INTO console_ranging_reports(id, orbital_station_id, packet_loss_percent, water_temperature_c, signal_noise_db, clock_drift_ppm, corruption_index, remark, recorded_at) VALUES
('60000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 0.2, 2.5, 45, 0.4, 0.1, 'Nominal recovered tile', now() - interval '2 hours'),
('60000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000002', 2.1, 3.2, 70, 5.2, 0.4, 'Elevated relay noise floor', now() - interval '1 hour');

INSERT INTO console_logs(id, username, operation, method, ip)
VALUES ('70000000-0000-0000-0000-000000000001', 'admin', 'initial seed', 'migration.003', '127.0.0.1');
