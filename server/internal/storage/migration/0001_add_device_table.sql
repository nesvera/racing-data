CREATE TABLE
    devices (
        id UUID PRIMARY KEY,
        name TEXT NOT NULL,
        external_id TEXT UNIQUE NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );