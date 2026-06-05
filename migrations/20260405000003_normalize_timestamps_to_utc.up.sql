SET LOCAL TIME ZONE 'UTC';

UPDATE users
SET otp_expiration_time = CASE
	WHEN otp_expiration_time IS NULL THEN NULL
	ELSE otp_expiration_time AT TIME ZONE 'UTC'
END,
	last_login_at = CASE
		WHEN last_login_at IS NULL THEN NULL
		ELSE last_login_at AT TIME ZONE 'UTC'
	END,
	created_at = created_at AT TIME ZONE 'UTC',
	updated_at = updated_at AT TIME ZONE 'UTC',
	deleted_at = CASE
		WHEN deleted_at IS NULL THEN NULL
		ELSE deleted_at AT TIME ZONE 'UTC'
	END;

UPDATE session_devices
SET created_at = created_at AT TIME ZONE 'UTC';
