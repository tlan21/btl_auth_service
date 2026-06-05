package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pgdb "auth_service_tryon/internal/adapter/outbound/postgres/generated"
	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/entity"
	"auth_service_tryon/internal/domain/valueobject"
)

// UserPGRepo implements port/outbound.UserRepository using pgx + sqlc.
type UserPGRepo struct {
	db *pgx.Conn
}

func NewUserPGRepo(db *pgx.Conn) *UserPGRepo {
	return &UserPGRepo{db: db}
}

func (r *UserPGRepo) GetByPhone(ctx context.Context, phone string) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	row, err := q.GetUserByPhone(ctx, pgtype.Text{String: phone, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("UserPGRepo.GetByPhone: %w", err)
	}
	return rowToEntity(row.ID, row.Uuid, row.Phone, row.Email, row.FullName, row.Address,
		row.PasswordHash, row.PhoneVerified, row.Status, row.CreatedAt, row.UpdatedAt), nil
}

func (r *UserPGRepo) GetByUUID(ctx context.Context, uuidStr string) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const query = `
	SELECT id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
	       last_login_at, created_at, updated_at
	FROM users
	WHERE uuid = $1 AND deleted_at IS NULL
	LIMIT 1`

	var (
		id            int64
		pgUUID        pgtype.UUID
		phone         pgtype.Text
		email         pgtype.Text
		fullName      string
		address       string
		passwordHash  string
		phoneVerified bool
		status        string
		lastLoginAt   pgtype.Timestamptz // scanned, not used
		createdAt     pgtype.Timestamptz
		updatedAt     pgtype.Timestamptz
	)

	err := r.db.QueryRow(ctx, query, uuidStr).Scan(
		&id, &pgUUID, &phone, &email, &fullName, &address,
		&passwordHash, &phoneVerified, &status,
		&lastLoginAt, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("UserPGRepo.GetByUUID: %w", err)
	}
	return rowToEntity(id, pgUUID, phone, email, fullName, address, passwordHash,
		phoneVerified, status, createdAt, updatedAt), nil
}

func (r *UserPGRepo) GetByID(ctx context.Context, id int64) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	row, err := q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("UserPGRepo.GetByID: %w", err)
	}
	return rowToEntity(row.ID, row.Uuid, row.Phone, row.Email, row.FullName, row.Address,
		row.PasswordHash, row.PhoneVerified, row.Status, row.CreatedAt, row.UpdatedAt), nil
}

func (r *UserPGRepo) GetByEmail(ctx context.Context, email string) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	row, err := q.GetUserByEmail(ctx, pgtype.Text{String: email, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("UserPGRepo.GetByEmail: %w", err)
	}
	return rowToEntity(row.ID, row.Uuid, row.Phone, row.Email, row.FullName, row.Address,
		row.PasswordHash, row.PhoneVerified, row.Status, row.CreatedAt, row.UpdatedAt), nil
}

func (r *UserPGRepo) CreateOAuthUser(ctx context.Context, email, _ string) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	newUUID := uuid.New()
	var pgUUID pgtype.UUID
	copy(pgUUID.Bytes[:], newUUID[:])
	pgUUID.Valid = true

	q := pgdb.New(r.db)
	row, err := q.CreateOAuthUser(ctx, pgdb.CreateOAuthUserParams{
		Uuid:  pgUUID,
		Email: pgtype.Text{String: email, Valid: email != ""},
	})
	if err != nil {
		return nil, fmt.Errorf("UserPGRepo.CreateOAuthUser: %w", err)
	}
	return rowToEntity(row.ID, row.Uuid, row.Phone, row.Email, row.FullName, row.Address,
		row.PasswordHash, row.PhoneVerified, row.Status, row.CreatedAt, row.UpdatedAt), nil
}

func (r *UserPGRepo) UpdateProfile(ctx context.Context, userID int64, email, fullName, address string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	err := q.UpdateUserProfile(ctx, pgdb.UpdateUserProfileParams{
		ID:       userID,
		Email:    pgtype.Text{String: email, Valid: email != ""},
		FullName: fullName,
		Address:  address,
	})
	if err != nil {
		return fmt.Errorf("UserPGRepo.UpdateProfile: %w", err)
	}
	return nil
}

func (r *UserPGRepo) UpdatePassword(ctx context.Context, userID int64, hash string, verified bool) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	err := q.UpdateUserPassword(ctx, pgdb.UpdateUserPasswordParams{
		ID:            userID,
		PasswordHash:  hash,
		PhoneVerified: verified,
	})
	if err != nil {
		return fmt.Errorf("UserPGRepo.UpdatePassword: %w", err)
	}
	return nil
}

// CreateEmailUser creates a new user for email+password registration.
// Sets status='active' and phone_verified=true atomically.
func (r *UserPGRepo) CreateEmailUser(ctx context.Context, email, fullName, passwordHash string) (*entity.UserAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	newUUID := uuid.New()
	var pgUUID pgtype.UUID
	copy(pgUUID.Bytes[:], newUUID[:])
	pgUUID.Valid = true

	const query = `
	INSERT INTO users (uuid, email, full_name, address, password_hash, status, phone_verified)
	VALUES ($1, $2, $3, '', $4, 'active', true)
	RETURNING id, uuid, phone, email, full_name, address, password_hash, phone_verified, status,
	          last_login_at, created_at, updated_at`

	var (
		id             int64
		pgUUIDOut      pgtype.UUID
		phone          pgtype.Text
		pgEmail        pgtype.Text
		pgFullName     string
		address        string
		pgPasswordHash string
		phoneVerified  bool
		status         string
		lastLoginAt    pgtype.Timestamptz // scanned, not used
		createdAt      pgtype.Timestamptz
		updatedAt      pgtype.Timestamptz
	)

	err := r.db.QueryRow(ctx, query, pgUUID,
		pgtype.Text{String: email, Valid: email != ""},
		fullName,
		passwordHash,
	).Scan(
		&id, &pgUUIDOut, &phone, &pgEmail, &pgFullName, &address,
		&pgPasswordHash, &phoneVerified, &status,
		&lastLoginAt, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("UserPGRepo.CreateEmailUser: %w", err)
	}
	return rowToEntity(id, pgUUIDOut, phone, pgEmail, pgFullName, address, pgPasswordHash,
		phoneVerified, status, createdAt, updatedAt), nil
}

func rowToEntity(
	id int64,
	pgUUID pgtype.UUID,
	phone pgtype.Text,
	email pgtype.Text,
	fullName string,
	address string,
	passwordHash string,
	phoneVerified bool,
	status string,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) *entity.UserAccount {
	uuidStr := fmt.Sprintf("%x-%x-%x-%x-%x",
		pgUUID.Bytes[0:4], pgUUID.Bytes[4:6], pgUUID.Bytes[6:8],
		pgUUID.Bytes[8:10], pgUUID.Bytes[10:16])

	var emailPtr *string
	if email.Valid {
		emailPtr = &email.String
	}

	phoneStr := ""
	if phone.Valid {
		phoneStr = phone.String
	}

	var createdAtTime, updatedAtTime time.Time
	if createdAt.Valid {
		createdAtTime = createdAt.Time.UTC()
	}
	if updatedAt.Valid {
		updatedAtTime = updatedAt.Time.UTC()
	}

	return entity.Reconstitute(
		id, uuidStr, phoneStr, passwordHash, emailPtr, fullName, address,
		phoneVerified, valueobject.AccountStatus(status),
		createdAtTime, updatedAtTime,
	)
}
