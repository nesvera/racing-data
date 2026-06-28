CREATE TABLE
    telemetry_events (
        id UUID PRIMARY KEY,
        device_id UUID NOT NULL REFERENCES devices (id),
        event_id TEXT UNIQUE NOT NULL,
        timestamp TIMESTAMPTZ NOT NULL,
        speed_kmh DOUBLE PRECISION,
        latitude DOUBLE PRECISION,
        longitude DOUBLE PRECISION,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    )