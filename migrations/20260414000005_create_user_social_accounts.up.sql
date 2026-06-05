-- migrations/20260414000005_create_user_social_accounts.up.sql
CREATE TABLE user_social_accounts (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_name       VARCHAR(30) NOT NULL,
    provider_user_id    VARCHAR(255) NOT NULL,
    social_email        VARCHAR(255),
    social_display_name VARCHAR(255),
    access_token        TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_social_provider UNIQUE (provider_name, provider_user_id)
);

CREATE INDEX idx_social_accounts_user_id       ON user_social_accounts (user_id);
CREATE INDEX idx_social_accounts_provider_uid  ON user_social_accounts (provider_name, provider_user_id);
