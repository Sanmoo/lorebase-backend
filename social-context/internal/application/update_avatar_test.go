package application

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"strings"
	"testing"

	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type updateAvatarRepo struct {
	profile *aggregate.UserProfile
	getErr  error
	saveErr error
	saved   *aggregate.UserProfile
}

func (r *updateAvatarRepo) GetProfile(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if r.profile == nil {
		return nil, sharederrors.NewNotFound("UserProfile")
	}
	return r.profile, nil
}
func (r *updateAvatarRepo) SaveProfile(ctx context.Context, p *aggregate.UserProfile) error {
	r.saved = p
	return r.saveErr
}
func (r *updateAvatarRepo) ListPublicProfiles(ctx context.Context) ([]*aggregate.UserProfile, error) {
	return nil, nil
}
func (r *updateAvatarRepo) Follow(ctx context.Context, relationship *entity.FollowRelationship) error {
	return nil
}
func (r *updateAvatarRepo) Unfollow(ctx context.Context, followerId, followedId valueobject.UserId) error {
	return nil
}
func (r *updateAvatarRepo) IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error) {
	return false, nil
}
func (r *updateAvatarRepo) ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return nil, nil
}
func (r *updateAvatarRepo) ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	return nil, nil
}
func (r *updateAvatarRepo) CountFollowing(ctx context.Context, userId valueobject.UserId) (int, error) {
	return 0, nil
}
func (r *updateAvatarRepo) CountFollowers(ctx context.Context, userId valueobject.UserId) (int, error) {
	return 0, nil
}
func (r *updateAvatarRepo) SaveActivityEvent(ctx context.Context, event *entity.ActivityEvent) error {
	return nil
}
func (r *updateAvatarRepo) GetFeed(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
	return nil, nil
}
func (r *updateAvatarRepo) ListActivityByUser(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
	return nil, nil
}

type avatarStorageMock struct {
	saveURL         string
	saveErr         error
	returnNilOutput bool
	deleteErr       error
	saved           ports.SaveAvatarInput
	deletedURL      string
	deleteCalls     int
}

func (s *avatarStorageMock) SaveAvatar(ctx context.Context, in ports.SaveAvatarInput) (*ports.SaveAvatarOutput, error) {
	s.saved = in
	if s.saveErr != nil {
		return nil, s.saveErr
	}
	_, _ = io.ReadAll(in.Content)
	if s.returnNilOutput {
		return nil, nil
	}
	return &ports.SaveAvatarOutput{URL: s.saveURL, Key: "avatars/user-1/new.webp"}, nil
}
func (s *avatarStorageMock) DeleteAvatarByURL(ctx context.Context, url string) error {
	s.deleteCalls++
	s.deletedURL = url
	return s.deleteErr
}

func TestUpdateAvatarUseCase_UpdatesExistingProfileAndDeletesOldAvatar(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "https://cdn.test/avatars/user-1/old.webp", true)}
	storage := &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-1/new.webp"}
	uc := NewUpdateAvatarUseCase(repo, storage)

	out, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/webp", Extension: ".webp", Size: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Profile.AvatarUrl != storage.saveURL {
		t.Fatalf("avatarUrl = %q", out.Profile.AvatarUrl)
	}
	if repo.saved == nil || repo.saved.DisplayName != "Alice" || !repo.saved.IsPublic {
		t.Fatalf("profile was not preserved and saved")
	}
	if storage.deleteCalls != 1 || storage.deletedURL != "https://cdn.test/avatars/user-1/old.webp" {
		t.Fatalf("old avatar delete calls=%d url=%q", storage.deleteCalls, storage.deletedURL)
	}
	if storage.saved.UserId.String() != "user-1" || storage.saved.ContentType != "image/webp" || storage.saved.Extension != ".webp" || storage.saved.Size != 3 {
		t.Fatalf("bad save input: %#v", storage.saved)
	}
}

func TestUpdateAvatarUseCase_CreatesMinimalProfileWhenMissing(t *testing.T) {
	repo := &updateAvatarRepo{}
	storage := &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-2/new.jpg"}
	uc := NewUpdateAvatarUseCase(repo, storage)

	out, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-2"), Content: bytes.NewReader([]byte("img")), ContentType: "image/jpeg", Extension: ".jpg", Size: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Profile.UserId.String() != "user-2" || out.Profile.AvatarUrl != storage.saveURL {
		t.Fatalf("bad profile: %#v", out.Profile)
	}
	if storage.deleteCalls != 0 || storage.deletedURL != "" {
		t.Fatalf("unexpected delete calls=%d url=%q", storage.deleteCalls, storage.deletedURL)
	}
}

func TestUpdateAvatarUseCase_DoesNotDeleteWhenOldAvatarIsEmpty(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "", true)}
	storage := &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-1/new.webp"}
	uc := NewUpdateAvatarUseCase(repo, storage)

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/webp", Extension: ".webp", Size: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if storage.deleteCalls != 0 || storage.deletedURL != "" {
		t.Fatalf("unexpected delete calls=%d url=%q", storage.deleteCalls, storage.deletedURL)
	}
}

func TestUpdateAvatarUseCase_DoesNotDeleteWhenOldAvatarEqualsSavedURL(t *testing.T) {
	avatarURL := "https://cdn.test/avatars/user-1/avatar.webp"
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", avatarURL, true)}
	storage := &avatarStorageMock{saveURL: avatarURL}
	uc := NewUpdateAvatarUseCase(repo, storage)

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/webp", Extension: ".webp", Size: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if storage.deleteCalls != 0 || storage.deletedURL != "" {
		t.Fatalf("unexpected delete calls=%d url=%q", storage.deleteCalls, storage.deletedURL)
	}
}

func TestLogAvatarDeleteFailure_WritesDefaultLogMessage(t *testing.T) {
	var buf bytes.Buffer
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	})

	logAvatarDeleteFailure(context.Background(), "https://cdn.test/avatars/user-1/old.webp", errors.New("delete failed"))

	got := buf.String()
	if !strings.Contains(got, `failed to delete old avatar "https://cdn.test/avatars/user-1/old.webp": delete failed`) {
		t.Fatalf("log output %q did not contain delete failure", got)
	}
}

func TestUpdateAvatarUseCase_IgnoresAndLogsOldAvatarDeleteFailure(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "https://cdn.test/avatars/user-1/old.webp", true)}
	deleteErr := errors.New("delete failed")
	storage := &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-1/new.webp", deleteErr: deleteErr}
	uc := NewUpdateAvatarUseCase(repo, storage)
	oldLogger := logAvatarDeleteFailure
	var loggedURL string
	var loggedErr error
	logAvatarDeleteFailure = func(ctx context.Context, avatarURL string, err error) {
		loggedURL = avatarURL
		loggedErr = err
	}
	t.Cleanup(func() { logAvatarDeleteFailure = oldLogger })

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/webp", Extension: ".webp", Size: 3})
	if err != nil {
		t.Fatalf("delete failure should be ignored, got %v", err)
	}
	if storage.deleteCalls != 1 || storage.deletedURL != "https://cdn.test/avatars/user-1/old.webp" {
		t.Fatalf("old avatar delete calls=%d url=%q", storage.deleteCalls, storage.deletedURL)
	}
	if loggedURL != "https://cdn.test/avatars/user-1/old.webp" || loggedErr != deleteErr {
		t.Fatalf("delete failure not logged: url=%q err=%v", loggedURL, loggedErr)
	}
}

func TestUpdateAvatarUseCase_PropagatesGetProfileError(t *testing.T) {
	repo := &updateAvatarRepo{getErr: errors.New("dynamo get down")}
	uc := NewUpdateAvatarUseCase(repo, &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-1/new.png"})

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/png", Extension: ".png", Size: 3})
	if err == nil || err.Error() != "update profile avatar: dynamo get down" {
		t.Fatalf("unexpected err: %v", err)
	}
	if repo.saved != nil {
		t.Fatalf("profile should not be saved after get profile error")
	}
}

func TestUpdateAvatarUseCase_PropagatesUploadError(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "", true)}
	uc := NewUpdateAvatarUseCase(repo, &avatarStorageMock{saveErr: errors.New("s3 down")})

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/png", Extension: ".png", Size: 3})
	if err == nil || err.Error() != "upload avatar: s3 down" {
		t.Fatalf("unexpected err: %v", err)
	}
	if repo.saved != nil {
		t.Fatalf("profile should not be saved after upload error")
	}
}

func TestUpdateAvatarUseCase_PropagatesSaveProfileErrorAndDeletesNewAvatar(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "", true), saveErr: errors.New("dynamo down")}
	storage := &avatarStorageMock{saveURL: "https://cdn.test/avatars/user-1/new.png", deleteErr: errors.New("delete ignored")}
	uc := NewUpdateAvatarUseCase(repo, storage)

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/png", Extension: ".png", Size: 3})
	if err == nil || err.Error() != "update profile avatar: dynamo down" {
		t.Fatalf("unexpected err: %v", err)
	}
	if storage.deletedURL != storage.saveURL {
		t.Fatalf("new avatar not deleted after profile save failure: %q", storage.deletedURL)
	}
}

func TestUpdateAvatarUseCase_NilSaveAvatarOutputReturnsUploadError(t *testing.T) {
	repo := &updateAvatarRepo{profile: aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Alice", "", true)}
	storage := &avatarStorageMock{returnNilOutput: true}
	uc := NewUpdateAvatarUseCase(repo, storage)

	_, err := uc.Execute(context.Background(), UpdateAvatarInput{UserId: valueobject.NewUserId("user-1"), Content: bytes.NewReader([]byte("img")), ContentType: "image/png", Extension: ".png", Size: 3})
	if err == nil || err.Error() != "upload avatar: storage returned nil output" {
		t.Fatalf("unexpected err: %v", err)
	}
	if repo.saved != nil {
		t.Fatalf("profile should not be saved after nil save output")
	}
}
