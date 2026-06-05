package redisadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"auth_service_tryon/internal/domain"
)

type signKeyData struct {
	SignKey      string `json:"sign_key"`
	BoundUserID int64  `json:"bound_user_id"`
}

type SignKeyRepo struct {
	rdb *redis.Client
}

func NewSignKeyRepo(rdb *redis.Client) *SignKeyRepo {
	return &SignKeyRepo{rdb: rdb}
}

// Save stores sign_key bound to userID (rule #17).
func (r *SignKeyRepo) Save(ctx context.Context, userID int64, signKey string, ttl time.Duration) error {
	data := signKeyData{SignKey: signKey, BoundUserID: userID}
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("SignKeyRepo.Save: %w", err)
	}
	key := fmt.Sprintf("temp_sig_key:%d", userID)
	return r.rdb.Set(ctx, key, b, ttl).Err()
}

// Validate checks sign_key exists AND belongs to userID (rule #17 — prevents IDOR).
func (r *SignKeyRepo) Validate(ctx context.Context, userID int64, signKey string) (bool, error) {
	key := fmt.Sprintf("temp_sig_key:%d", userID)
	val, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil // expired or not found
		}
		return false, fmt.Errorf("SignKeyRepo.Validate: %w", err)
	}
	var data signKeyData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return false, domain.ErrSignKeyInvalid
	}
	// Both sign_key AND bound_user_id must match
	if data.SignKey != signKey || data.BoundUserID != userID {
		return false, domain.ErrSignKeyUserMismatch
	}
	return true, nil
}

func (r *SignKeyRepo) Delete(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("temp_sig_key:%d", userID)
	return r.rdb.Del(ctx, key).Err()
}
