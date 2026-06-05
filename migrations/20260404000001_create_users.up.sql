-- migrations/20260404000001_create_users.up.sql
CREATE TABLE users (
    id                  BIGSERIAL PRIMARY KEY,
    uuid                UUID NOT NULL DEFAULT gen_random_uuid(),
    phone               VARCHAR(20),
    email               VARCHAR(255),
    password_hash       TEXT NOT NULL DEFAULT '',
    phone_verified      BOOLEAN NOT NULL DEFAULT false,
    status              VARCHAR(30) NOT NULL DEFAULT 'pending_verification',
    otp_code            VARCHAR(6),
    otp_expiration_time TIMESTAMPTZ,
    otp_retry_count     SMALLINT NOT NULL DEFAULT 0,
    last_login_at       TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ,
    CONSTRAINT chk_users_status CHECK (
        status IN ('pending_verification', 'active', 'suspended', 'deleted')
    ),
    CONSTRAINT chk_users_otp_retry CHECK (otp_retry_count >= 0)
);

CREATE UNIQUE INDEX ux_users_phone ON users (phone)
    WHERE phone IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX ux_users_email ON users (email)
    WHERE email IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_users_status ON users (status);
CREATE INDEX idx_users_uuid   ON users (uuid);
