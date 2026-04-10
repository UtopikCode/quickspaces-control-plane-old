package account

import (
	"testing"
	"time"
)

func TestAccountToResponse(t *testing.T) {
	acc := &Account{
		AccountID:      "test-account-1",
		Provider:       "github",
		ProviderUserID: "12345",
		Username:       "testuser",
		Email:          "test@example.com",
		AvatarURL:      "https://avatars.githubusercontent.com/u/12345",
		CreatedAt:      time.Now(),
	}

	resp := acc.ToResponse()

	if resp.AccountID != acc.AccountID {
		t.Errorf("Expected AccountID %s, got %s", acc.AccountID, resp.AccountID)
	}
	if resp.Provider != acc.Provider {
		t.Errorf("Expected Provider %s, got %s", acc.Provider, resp.Provider)
	}
	if resp.Username != acc.Username {
		t.Errorf("Expected Username %s, got %s", acc.Username, resp.Username)
	}
	if resp.Email != acc.Email {
		t.Errorf("Expected Email %s, got %s", acc.Email, resp.Email)
	}
	if resp.AvatarURL != acc.AvatarURL {
		t.Errorf("Expected AvatarURL %s, got %s", acc.AvatarURL, resp.AvatarURL)
	}
}

func TestAccountResponseOmitsEmptyFields(t *testing.T) {
	acc := &Account{
		AccountID:      "test-account-2",
		Provider:       "github",
		ProviderUserID: "67890",
		Username:       "anotheruser",
		CreatedAt:      time.Now(),
		// Email and AvatarURL are empty
	}

	resp := acc.ToResponse()

	if resp.Email != "" {
		t.Errorf("Expected empty Email, got %s", resp.Email)
	}
	if resp.AvatarURL != "" {
		t.Errorf("Expected empty AvatarURL, got %s", resp.AvatarURL)
	}
}

func TestAccountCreationTimestamp(t *testing.T) {
	now := time.Now()
	acc := &Account{
		AccountID: "test-account-3",
		Provider:  "github",
		CreatedAt: now,
	}

	if acc.CreatedAt != now {
		t.Errorf("Expected CreatedAt %v, got %v", now, acc.CreatedAt)
	}
}
