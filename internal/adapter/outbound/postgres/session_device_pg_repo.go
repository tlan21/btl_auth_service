package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pgdb "auth_service_tryon/internal/adapter/outbound/postgres/generated"
	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
)

// SessionDevicePGRepo implements outbound.SessionDeviceRepository using pgx + sqlc.
type SessionDevicePGRepo struct {
	db *pgx.Conn
}

func NewSessionDevicePGRepo(db *pgx.Conn) *SessionDevicePGRepo {
	return &SessionDevicePGRepo{db: db}
}

func (r *SessionDevicePGRepo) Create(ctx context.Context, s outbound.SessionDevice) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	jtiUUID := pgtype.UUID{}
	if err := jtiUUID.Scan(s.JTI); err != nil {
		return fmt.Errorf("SessionDevicePGRepo.Create: parse jti uuid: %w", err)
	}

	q := pgdb.New(r.db)
	if err := q.CreateSessionDevice(ctx, pgdb.CreateSessionDeviceParams{
		Jti:         jtiUUID,
		UserID:      s.UserID,
		Exp:         s.Exp,
		UserAgent:   pgtype.Text{String: s.UserAgent, Valid: s.UserAgent != ""},
		DeviceToken: s.DeviceToken,
		DeviceName:  s.DeviceName,
	}); err != nil {
		return fmt.Errorf("SessionDevicePGRepo.Create: %w", err)
	}
	return nil
}

func (r *SessionDevicePGRepo) CountActiveByUserID(ctx context.Context, userID int64) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	count, err := q.CountActiveSessionsByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("SessionDevicePGRepo.CountActiveByUserID: %w", err)
	}
	return int(count), nil
}

func (r *SessionDevicePGRepo) GetOldestActive(ctx context.Context, userID int64) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	jti, err := q.GetOldestActiveSession(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("SessionDevicePGRepo.GetOldestActive: %w", err)
	}
	return jti, nil
}

func (r *SessionDevicePGRepo) RevokeByJTI(ctx context.Context, jti string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	jtiUUID := pgtype.UUID{}
	if err := jtiUUID.Scan(jti); err != nil {
		return fmt.Errorf("SessionDevicePGRepo.RevokeByJTI: parse jti uuid: %w", err)
	}

	q := pgdb.New(r.db)
	if err := q.RevokeSessionByJTI(ctx, jtiUUID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSessionNotFound
		}
		return fmt.Errorf("SessionDevicePGRepo.RevokeByJTI: %w", err)
	}
	return nil
}

func (r *SessionDevicePGRepo) RevokeAllByUserID(ctx context.Context, userID int64) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	if err := q.RevokeAllSessionsByUserID(ctx, userID); err != nil {
		return fmt.Errorf("SessionDevicePGRepo.RevokeAllByUserID: %w", err)
	}
	return nil
}
