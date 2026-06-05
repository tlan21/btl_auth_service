-- name: GetUserByPhone :one
SELECT id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
       otp_code, otp_expiration_time, otp_retry_count,
       last_login_at, created_at, updated_at
FROM users
WHERE phone = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByID :one
SELECT id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
       otp_code, otp_expiration_time, otp_retry_count,
       last_login_at, created_at, updated_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (uuid, phone, email, full_name, address, password_hash, status, phone_verified)
VALUES ($1, $2, $3, $4, $5, $6, 'pending_verification', false)
RETURNING id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
          otp_code, otp_expiration_time, otp_retry_count,
          last_login_at, created_at, updated_at;

-- name: UpdateUserProfile :exec
UPDATE users
SET email      = $2,
    full_name  = $3,
    address    = $4,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateUserOTP :exec
UPDATE users
SET otp_code            = $2,
    otp_expiration_time = $3,
    otp_retry_count     = $4,
    updated_at          = NOW()
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash  = $2,
    phone_verified = $3,
    status         = 'active',
    updated_at     = NOW()
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
       otp_code, otp_expiration_time, otp_retry_count,
       last_login_at, created_at, updated_at
FROM users
WHERE email = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateOAuthUser :one
INSERT INTO users (uuid, email, full_name, address, password_hash, status, phone_verified)
VALUES ($1, $2, '', '', '', 'active', false)
RETURNING id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
          otp_code, otp_expiration_time, otp_retry_count,
          last_login_at, created_at, updated_at;
