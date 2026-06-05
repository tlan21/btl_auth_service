package redisadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"auth_service_tryon/internal/domain/entity"
	"auth_service_tryon/internal/domain/valueobject"
)

type userCacheData struct {
	ID            int64   `json:"id"`
	UUID          string  `json:"uuid"`
	Phone         string  `json:"phone"`
	Email         *string `json:"email,omitempty"`
	FullName      string  `json:"full_name,omitempty"`
	Address       string  `json:"address,omitempty"`
	PasswordHash  string  `json:"password_hash"`
	PhoneVerified bool    `json:"phone_verified"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at,omitempty"` // RFC3339 UTC
	UpdatedAt     string  `json:"updated_at,omitempty"` // RFC3339 UTC
}

type UserCacheRepo struct {
	rdb *redis.Client
}

func NewUserCacheRepo(rdb *redis.Client) *UserCacheRepo {
	return &UserCacheRepo{rdb: rdb}
}

func (r *UserCacheRepo) GetUser(ctx context.Context, phone string) (*entity.UserAccount, error) {
	key := fmt.Sprintf("user.:%s", phone)
	val, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("UserCacheRepo.GetUser: %w", err)
	}
	var data userCacheData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, fmt.Errorf("UserCacheRepo.GetUser: unmarshal: %w", err)
	}
	var createdAt, updatedAt time.Time
	if data.CreatedAt != "" {
		createdAt, _ = time.Parse(time.RFC3339, data.CreatedAt)
	}
	if data.UpdatedAt != "" {
		updatedAt, _ = time.Parse(time.RFC3339, data.UpdatedAt)
	}
	return entity.Reconstitute(
		data.ID, data.UUID, data.Phone, data.PasswordHash, data.Email, data.FullName, data.Address,
		data.PhoneVerified, valueobject.AccountStatus(data.Status),
		createdAt, updatedAt,
	), nil
}

func (r *UserCacheRepo) SetUser(ctx context.Context, u *entity.UserAccount, ttl time.Duration) error {
	data := userCacheData{
		ID: u.ID(), UUID: u.UUID(), Phone: u.Phone(),
		Email: u.Email(), FullName: u.FullName(), PasswordHash: u.PasswordHash(),
		Address:       u.Address(),
		PhoneVerified: u.PhoneVerified(), Status: string(u.Status()),
		CreatedAt: u.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt: u.UpdatedAt().UTC().Format(time.RFC3339),
	}
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("UserCacheRepo.SetUser: marshal: %w", err)
	}
	key := fmt.Sprintf("user.:%s", u.Phone())
	return r.rdb.Set(ctx, key, b, ttl).Err()
}

func (r *UserCacheRepo) InvalidateUser(ctx context.Context, phone string) error {
	key := fmt.Sprintf("user.:%s", phone)
	return r.rdb.Del(ctx, key).Err()
}
