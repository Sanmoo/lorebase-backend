package aggregate

import (
	"testing"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

func TestNewUserProfile(t *testing.T) {
	uid := valueobject.NewUserId("user-123")
	profile := NewUserProfile(uid, "Fulano", "https://example.com/avatar.jpg", true)

	if profile.UserId.String() != "user-123" {
		t.Errorf("expected userId 'user-123', got '%s'", profile.UserId.String())
	}
	if profile.DisplayName != "Fulano" {
		t.Errorf("expected DisplayName 'Fulano', got '%s'", profile.DisplayName)
	}
	if profile.AvatarUrl != "https://example.com/avatar.jpg" {
		t.Errorf("unexpected AvatarUrl")
	}
	if !profile.IsPublic {
		t.Error("expected IsPublic true")
	}
	if profile.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestUserProfile_Update(t *testing.T) {
	profile := NewUserProfile(valueobject.NewUserId("user-123"), "Old", "", false)
	profile.Update("New", "https://new.com/avatar.jpg", true)

	if profile.DisplayName != "New" {
		t.Errorf("expected DisplayName 'New', got '%s'", profile.DisplayName)
	}
	if profile.AvatarUrl != "https://new.com/avatar.jpg" {
		t.Errorf("unexpected AvatarUrl")
	}
	if !profile.IsPublic {
		t.Error("expected IsPublic true after update")
	}
}

func TestUserProfile_MakePrivate(t *testing.T) {
	profile := NewUserProfile(valueobject.NewUserId("user-123"), "Name", "", true)
	profile.Update("Name", "", false)

	if profile.IsPublic {
		t.Error("expected IsPublic false after update to private")
	}
}
