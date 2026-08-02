-- PostgreSQL Initial Migration Up Script for Platform Satya
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Table: user_accounts
CREATE TABLE IF NOT EXISTS user_accounts (
    user_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'FIELD_OFFICER',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: events
CREATE TABLE IF NOT EXISTS events (
    event_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    venue_name VARCHAR(255) NOT NULL,
    venue_capacity INT NOT NULL DEFAULT 0,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: ticket_tiers
CREATE TABLE IF NOT EXISTS ticket_tiers (
    tier_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_id UUID NOT NULL REFERENCES events(event_id) ON DELETE CASCADE,
    tier_name VARCHAR(100) NOT NULL,
    price NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    total_quota INT NOT NULL DEFAULT 0,
    available_quota INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: attendees
CREATE TABLE IF NOT EXISTS attendees (
    attendee_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone_number VARCHAR(30) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: tickets
CREATE TABLE IF NOT EXISTS tickets (
    ticket_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_id UUID NOT NULL REFERENCES events(event_id) ON DELETE CASCADE,
    tier_id UUID NOT NULL REFERENCES ticket_tiers(tier_id) ON DELETE RESTRICT,
    attendee_id UUID NOT NULL REFERENCES attendees(attendee_id) ON DELETE RESTRICT,
    ticket_code VARCHAR(64) NOT NULL UNIQUE,
    status VARCHAR(30) NOT NULL DEFAULT 'ISSUED',
    checked_in_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: checkin_logs
CREATE TABLE IF NOT EXISTS checkin_logs (
    log_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ticket_id UUID NOT NULL REFERENCES tickets(ticket_id) ON DELETE CASCADE,
    scanned_by UUID NOT NULL REFERENCES user_accounts(user_id),
    scanned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gate_location VARCHAR(100) NOT NULL,
    device_id VARCHAR(100) NOT NULL,
    is_offline_sync BOOLEAN NOT NULL DEFAULT FALSE
);

-- Indexes for High Performance
CREATE UNIQUE INDEX IF NOT EXISTS idx_tickets_code ON tickets(ticket_code);
CREATE INDEX IF NOT EXISTS idx_tickets_event_status ON tickets(event_id, status);
CREATE INDEX IF NOT EXISTS idx_checkin_logs_ticket ON checkin_logs(ticket_id);
CREATE INDEX IF NOT EXISTS idx_checkin_logs_scanned_at ON checkin_logs(scanned_at DESC);

-- Initial Seed Data: Super Admin User
INSERT INTO user_accounts (username, email, password_hash, full_name, role)
VALUES ('admin', 'admin@satya.event.id', '$2a$10$w82JcQ6N1y8QJ7M5M1G9aO6kY/E0w9jJ9X.E3Qk1V.gM1Y2b4K5aO', 'System Administrator', 'SYSTEM_ADMIN')
ON CONFLICT (username) DO NOTHING;
