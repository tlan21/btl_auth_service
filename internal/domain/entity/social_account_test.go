package entity_test

import (
	"testing"
	"time"

	"auth_service_tryon/internal/domain/entity"
	"github.com/stretchr/testify/assert"
)

func TestNewSocialAccount_OK(t *testing.T) {
	sa := entity.NewSocialAccount(42, "google", "google-uid-123", "user@gmail.com", "Nguyen Van A", "token-abc")
	assert.Equal(t, int64(42), sa.UserID())
	assert.Equal(t, "google", sa.ProviderName())
	assert.Equal(t, "google-uid-123", sa.ProviderUserID())
	assert.Equal(t, "user@gmail.com", sa.SocialEmail())
	assert.Equal(t, "Nguyen Van A", sa.SocialDisplayName())
	assert.Equal(t, "token-abc", sa.AccessToken())
	assert.Equal(t, int64(0), sa.ID()) // ID is 0 before DB insert
}

func TestReconstituteSocialAccount_AllFields(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	sa := entity.ReconstituteSocialAccount(1, 42, "facebook", "fb-uid-999", "fb@fb.com", "FB User", "long-token", created, updated)
	assert.Equal(t, int64(1), sa.ID())
	assert.Equal(t, int64(42), sa.UserID())
	assert.Equal(t, "facebook", sa.ProviderName())
	assert.Equal(t, "fb-uid-999", sa.ProviderUserID())
	assert.Equal(t, "fb@fb.com", sa.SocialEmail())
	assert.Equal(t, "FB User", sa.SocialDisplayName())
	assert.Equal(t, "long-token", sa.AccessToken())
	assert.Equal(t, created, sa.CreatedAt())
	assert.Equal(t, updated, sa.UpdatedAt())
}

func TestSocialAccount_UpdateToken(t *testing.T) {
	sa := entity.NewSocialAccount(10, "google", "uid", "e@g.com", "Name", "old-token")
	before := sa.UpdatedAt()
	time.Sleep(time.Millisecond)
	sa.UpdateToken("new-token")
	assert.Equal(t, "new-token", sa.AccessToken())
	assert.True(t, sa.UpdatedAt().After(before), "updatedAt should advance after UpdateToken")
}

func TestSocialAccount_UpdateDisplayNameIfEmpty_SetsWhenEmpty(t *testing.T) {
	sa := entity.NewSocialAccount(10, "google", "uid", "e@g.com", "", "token")
	sa.UpdateDisplayNameIfEmpty("New Name")
	assert.Equal(t, "New Name", sa.SocialDisplayName())
}

func TestSocialAccount_UpdateDisplayNameIfEmpty_DoesNotOverwrite(t *testing.T) {
	sa := entity.NewSocialAccount(10, "google", "uid", "e@g.com", "Existing", "token")
	sa.UpdateDisplayNameIfEmpty("Other Name")
	assert.Equal(t, "Existing", sa.SocialDisplayName())
}

func TestSocialAccount_UpdateDisplayNameIfEmpty_IgnoresEmptyArg(t *testing.T) {
	sa := entity.NewSocialAccount(10, "google", "uid", "e@g.com", "", "token")
	sa.UpdateDisplayNameIfEmpty("")
	assert.Equal(t, "", sa.SocialDisplayName()) // should remain empty
}
