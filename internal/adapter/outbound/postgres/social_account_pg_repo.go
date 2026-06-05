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
	"auth_service_tryon/internal/domain/entity"
)

// SocialAccountPGRepo implements port/outbound.SocialAccountRepository using pgx + sqlc.
type SocialAccountPGRepo struct {
	db *pgx.Conn
}

func NewSocialAccountPGRepo(db *pgx.Conn) *SocialAccountPGRepo {
	return &SocialAccountPGRepo{db: db}
}

func (r *SocialAccountPGRepo) GetByProvider(ctx context.Context, providerName, providerUserID string) (*entity.SocialAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	row, err := q.GetSocialAccountByProvider(ctx, pgdb.GetSocialAccountByProviderParams{
		ProviderName:   providerName,
		ProviderUserID: providerUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("SocialAccountPGRepo.GetByProvider: %w", err)
	}
	return socialRowToEntity(row.ID, row.UserID, row.ProviderName, row.ProviderUserID,
		row.SocialEmail, row.SocialDisplayName, row.AccessToken,
		row.CreatedAt, row.UpdatedAt), nil
}

func (r *SocialAccountPGRepo) Upsert(ctx context.Context, sa *entity.SocialAccount) (*entity.SocialAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	q := pgdb.New(r.db)
	row, err := q.UpsertSocialAccount(ctx, pgdb.UpsertSocialAccountParams{
		UserID:            sa.UserID(),
		ProviderName:      sa.ProviderName(),
		ProviderUserID:    sa.ProviderUserID(),
		SocialEmail:       pgtype.Text{String: sa.SocialEmail(), Valid: sa.SocialEmail() != ""},
		SocialDisplayName: pgtype.Text{String: sa.SocialDisplayName(), Valid: sa.SocialDisplayName() != ""},
		AccessToken:       pgtype.Text{String: sa.AccessToken(), Valid: sa.AccessToken() != ""},
	})
	if err != nil {
		return nil, fmt.Errorf("SocialAccountPGRepo.Upsert: %w", err)
	}
	return socialRowToEntity(row.ID, row.UserID, row.ProviderName, row.ProviderUserID,
		row.SocialEmail, row.SocialDisplayName, row.AccessToken,
		row.CreatedAt, row.UpdatedAt), nil
}

func socialRowToEntity(
	id, userID int64,
	providerName, providerUserID string,
	socialEmail, socialDisplayName, accessToken pgtype.Text,
	createdAt, updatedAt pgtype.Timestamptz,
) *entity.SocialAccount {
	email := ""
	if socialEmail.Valid {
		email = socialEmail.String
	}
	displayName := ""
	if socialDisplayName.Valid {
		displayName = socialDisplayName.String
	}
	token := ""
	if accessToken.Valid {
		token = accessToken.String
	}
	var created, updated time.Time
	if createdAt.Valid {
		created = createdAt.Time.UTC()
	}
	if updatedAt.Valid {
		updated = updatedAt.Time.UTC()
	}
	return entity.ReconstituteSocialAccount(
		id, userID, providerName, providerUserID,
		email, displayName, token, created, updated,
	)
}
