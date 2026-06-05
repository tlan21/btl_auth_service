package redisadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
)

const (
	tokenKeyPrefix  = "token."
	tokenUsedSuffix = ".used"
	userTokenSetKey = "token.users_token.%d"
)

// TokenRepo implements outbound.TokenRepository using Redis.
type TokenRepo struct {
	rdb *redis.Client
}

func NewTokenRepo(rdb *redis.Client) *TokenRepo {
	return &TokenRepo{rdb: rdb}
}

func (r *TokenRepo) Save(ctx context.Context, jti string, payload outbound.TokenPayload, ttl time.Duration) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("TokenRepo.Save: marshal: %w", err)
	}
	return r.rdb.Set(ctx, tokenKeyPrefix+jti, b, ttl).Err()
}

func (r *TokenRepo) Get(ctx context.Context, jti string) (*outbound.TokenPayload, error) {
	val, err := r.rdb.Get(ctx, tokenKeyPrefix+jti).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("TokenRepo.Get: %w", err)
	}
	var p outbound.TokenPayload
	if err := json.Unmarshal([]byte(val), &p); err != nil {
		return nil, fmt.Errorf("TokenRepo.Get: unmarshal: %w", err)
	}
	return &p, nil
}

// MarkUsed sets the .used flag for a refresh token atomically via SetNX.
// If the key already exists the token was already used (replay attack).
func (r *TokenRepo) MarkUsed(ctx context.Context, jti string) error {
	mainKey := tokenKeyPrefix + jti
	ttl, err := r.rdb.TTL(ctx, mainKey).Result()
	if err != nil || ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	set, err := r.rdb.SetNX(ctx, mainKey+tokenUsedSuffix, "true", ttl).Result()
	if err != nil {
		return fmt.Errorf("TokenRepo.MarkUsed: %w", err)
	}
	if !set {
		return domain.ErrSignKeyInvalid
	}
	return nil
}

func (r *TokenRepo) IsUsed(ctx context.Context, jti string) (bool, error) {
	exists, err := r.rdb.Exists(ctx, tokenKeyPrefix+jti+tokenUsedSuffix).Result()
	if err != nil {
		return false, fmt.Errorf("TokenRepo.IsUsed: %w", err)
	}
	return exists > 0, nil
}

func (r *TokenRepo) Revoke(ctx context.Context, jti string) error {
	key := tokenKeyPrefix + jti
	val, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return fmt.Errorf("TokenRepo.Revoke: get: %w", err)
	}
	var p outbound.TokenPayload
	if err := json.Unmarshal([]byte(val), &p); err != nil {
		return fmt.Errorf("TokenRepo.Revoke: unmarshal: %w", err)
	}
	p.Revoked = true
	b, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("TokenRepo.Revoke: marshal: %w", err)
	}
	ttl, _ := r.rdb.TTL(ctx, key).Result()
	if ttl <= 0 {
		ttl = time.Minute
	}
	return r.rdb.Set(ctx, key, b, ttl).Err()
}

func (r *TokenRepo) RevokeAllByUserID(ctx context.Context, userID int64) error {
	setKey := fmt.Sprintf(userTokenSetKey, userID)
	jtis, err := r.rdb.SMembers(ctx, setKey).Result()
	if err != nil {
		return fmt.Errorf("TokenRepo.RevokeAllByUserID: smembers: %w", err)
	}
	for _, jti := range jtis {
		_ = r.Revoke(ctx, jti)
	}
	return nil
}

func (r *TokenRepo) AddToUserSet(ctx context.Context, userID int64, jti string, ttl time.Duration) error {
	setKey := fmt.Sprintf(userTokenSetKey, userID)
	pipe := r.rdb.Pipeline()
	pipe.SAdd(ctx, setKey, jti)
	pipe.Expire(ctx, setKey, ttl)
	_, err := pipe.Exec(ctx)
	return err
}
