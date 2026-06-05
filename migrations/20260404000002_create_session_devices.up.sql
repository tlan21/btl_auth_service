CREATE TABLE session_devices (
    id              BIGSERIAL PRIMARY KEY,
    jti             UUID NOT NULL UNIQUE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exp             BIGINT NOT NULL,
    user_agent      TEXT,
    revoked         BOOLEAN NOT NULL DEFAULT false,
    device_token    TEXT NOT NULL DEFAULT '',
    device_name     TEXT NOT NULL DEFAULT '',
    device_platform SMALLINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Partial index: only non-revoked sessions, ordered by created_at for oldest-first eviction
CREATE INDEX idx_session_devices_user_active ON session_devices (user_id, created_at)
    WHERE revoked = false;
