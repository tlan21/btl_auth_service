-- name: GetSocialAccountByProvider :one
SELECT id, user_id, provider_name, provider_user_id,
       social_email, social_display_name, access_token,
       created_at, updated_at
FROM user_social_accounts
WHERE provider_name = $1 AND provider_user_id = $2
LIMIT 1;

-- name: UpsertSocialAccount :one
INSERT INTO user_social_accounts
    (user_id, provider_name, provider_user_id, social_email, social_display_name, access_token)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (provider_name, provider_user_id)
DO UPDATE SET
    access_token        = EXCLUDED.access_token,
    social_display_name = CASE
        WHEN user_social_accounts.social_display_name = '' OR user_social_accounts.social_display_name IS NULL
        THEN EXCLUDED.social_display_name
        ELSE user_social_accounts.social_display_name
    END,
    updated_at = NOW()
RETURNING id, user_id, provider_name, provider_user_id,
          social_email, social_display_name, access_token,
          created_at, updated_at;
