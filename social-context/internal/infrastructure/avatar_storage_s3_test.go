package infrastructure

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type fakeAvatarS3Client struct {
	putInput    *s3.PutObjectInput
	deleteInput *s3.DeleteObjectInput
	putErr      error
	deleteErr   error
}

func (c *fakeAvatarS3Client) PutObject(ctx context.Context, input *s3.PutObjectInput, opts ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	c.putInput = input
	if input.Body != nil {
		_, _ = io.ReadAll(input.Body)
	}
	if c.putErr != nil {
		return nil, c.putErr
	}
	return &s3.PutObjectOutput{}, nil
}

func (c *fakeAvatarS3Client) DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, opts ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	c.deleteInput = input
	if c.deleteErr != nil {
		return nil, c.deleteErr
	}
	return &s3.DeleteObjectOutput{}, nil
}

func TestS3AvatarStorage_SaveAvatarStoresObjectAndReturnsStablePublicURL(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets/", func() string { return "fixed-id" })

	out, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("user-1"),
		Content:     strings.NewReader("image bytes"),
		ContentType: "image/webp",
		Extension:   ".webp",
		Size:        11,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.Key != "avatars/user-1/fixed-id.webp" {
		t.Fatalf("key = %q", out.Key)
	}
	if out.URL != "https://cdn.example.test/assets/avatars/user-1/fixed-id.webp" {
		t.Fatalf("url = %q", out.URL)
	}
	if client.putInput == nil {
		t.Fatalf("PutObject was not called")
	}
	if *client.putInput.Bucket != "avatar-bucket" || *client.putInput.Key != out.Key {
		t.Fatalf("bad put target: %#v", client.putInput)
	}
	if client.putInput.ContentType == nil || *client.putInput.ContentType != "image/webp" {
		t.Fatalf("content type = %#v", client.putInput.ContentType)
	}
	if client.putInput.ContentLength == nil || *client.putInput.ContentLength != 11 {
		t.Fatalf("content length = %#v", client.putInput.ContentLength)
	}
	if client.putInput.ACL != types.ObjectCannedACLPublicRead {
		t.Fatalf("acl = %q", client.putInput.ACL)
	}
}

func TestS3AvatarStorage_SaveAvatarNormalizesExtensionAndTrailingSlash(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/base", func() string { return "id-without-dot" })

	out, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("user-2"),
		Content:     strings.NewReader("png"),
		ContentType: "image/png",
		Extension:   "png",
		Size:        3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Key != "avatars/user-2/id-without-dot.png" {
		t.Fatalf("key = %q", out.Key)
	}
	if out.URL != "https://cdn.example.test/base/avatars/user-2/id-without-dot.png" {
		t.Fatalf("url = %q", out.URL)
	}
	if client.putInput.ACL != types.ObjectCannedACLPublicRead {
		t.Fatalf("acl = %q", client.putInput.ACL)
	}
}

func TestS3AvatarStorage_DeleteAvatarByURLDeletesOnlyConfiguredPublicBaseURL(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets/", nil)

	if err := storage.DeleteAvatarByURL(context.Background(), "https://other.example.test/assets/avatars/user-1/old.webp"); err != nil {
		t.Fatalf("unexpected non-owned delete error: %v", err)
	}
	if client.deleteInput != nil {
		t.Fatalf("deleted non-owned URL: %#v", client.deleteInput)
	}

	if err := storage.DeleteAvatarByURL(context.Background(), "https://cdn.example.test/assets/avatars/user-1/old.webp"); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if client.deleteInput == nil {
		t.Fatalf("DeleteObject was not called")
	}
	if *client.deleteInput.Bucket != "avatar-bucket" || *client.deleteInput.Key != "avatars/user-1/old.webp" {
		t.Fatalf("bad delete input: %#v", client.deleteInput)
	}
}

func TestS3AvatarStorage_DeleteAvatarByURLPropagatesOwnedDeleteError(t *testing.T) {
	client := &fakeAvatarS3Client{deleteErr: errors.New("s3 delete failed")}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", nil)

	err := storage.DeleteAvatarByURL(context.Background(), "https://cdn.example.test/assets/avatars/user-1/old.webp")
	if err == nil || !strings.Contains(err.Error(), "delete avatar") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestS3AvatarStorage_SaveAvatarUsesDefaultIDGenerator(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", nil)

	out, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("user-3"),
		Content:     strings.NewReader("jpeg"),
		ContentType: "image/jpeg",
		Extension:   ".jpeg",
		Size:        4,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(out.Key, "avatars/user-3/") || !strings.HasSuffix(out.Key, ".jpeg") {
		t.Fatalf("key does not include expected generated jpeg path: %q", out.Key)
	}
	if out.URL != "https://cdn.example.test/assets/"+out.Key {
		t.Fatalf("url = %q", out.URL)
	}
}

func TestS3AvatarStorage_SaveAvatarAllowsCognitoUserIDCharactersAndUppercaseExtension(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", func() string { return "fixed-id" })

	out, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("User_1-2.3:4@example.com"),
		Content:     strings.NewReader("jpg"),
		ContentType: "image/jpeg",
		Extension:   "JPG",
		Size:        3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Key != "avatars/User_1-2.3:4@example.com/fixed-id.jpg" {
		t.Fatalf("key = %q", out.Key)
	}
}

func TestS3AvatarStorage_SaveAvatarRejectsMaliciousUserID(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", func() string { return "fixed-id" })

	_, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("../evil"),
		Content:     strings.NewReader("png"),
		ContentType: "image/png",
		Extension:   ".png",
		Size:        3,
	})
	if err == nil || !strings.Contains(err.Error(), "invalid user id") {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.putInput != nil {
		t.Fatalf("PutObject called for invalid user id: %#v", client.putInput)
	}
}

func TestS3AvatarStorage_SaveAvatarRejectsMaliciousExtension(t *testing.T) {
	tests := []string{"../shell.php", ""}
	for _, extension := range tests {
		t.Run(extension, func(t *testing.T) {
			client := &fakeAvatarS3Client{}
			storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", func() string { return "fixed-id" })

			_, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
				UserId:      valueobject.NewUserId("user-1"),
				Content:     strings.NewReader("php"),
				ContentType: "application/octet-stream",
				Extension:   extension,
				Size:        3,
			})
			if err == nil || !strings.Contains(err.Error(), "invalid extension") {
				t.Fatalf("unexpected error: %v", err)
			}
			if client.putInput != nil {
				t.Fatalf("PutObject called for invalid extension: %#v", client.putInput)
			}
		})
	}
}

func TestS3AvatarStorage_SaveAvatarPropagatesPutError(t *testing.T) {
	client := &fakeAvatarS3Client{putErr: errors.New("s3 put failed")}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", func() string { return "fixed-id" })

	_, err := storage.SaveAvatar(context.Background(), ports.SaveAvatarInput{
		UserId:      valueobject.NewUserId("user-4"),
		Content:     strings.NewReader("png"),
		ContentType: "image/png",
		Extension:   ".png",
		Size:        3,
	})
	if err == nil || !strings.Contains(err.Error(), "save avatar") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestS3AvatarStorage_DeleteAvatarByURLSkipsEmptyKey(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", nil)

	if err := storage.DeleteAvatarByURL(context.Background(), "https://cdn.example.test/assets/"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.deleteInput != nil {
		t.Fatalf("deleted empty key: %#v", client.deleteInput)
	}
}

func TestS3AvatarStorage_DeleteAvatarByURLIgnoresUnsafeURLs(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "external URL", url: "https://other.example.test/assets/avatars/user-1/old.webp"},
		{name: "non-avatar under same base", url: "https://cdn.example.test/assets/profiles/user-1/old.webp"},
		{name: "too many path components", url: "https://cdn.example.test/assets/avatars/user-1/nested/old.webp"},
		{name: "unsafe user id", url: "https://cdn.example.test/assets/avatars/..%2Fuser/old.webp"},
		{name: "unsafe filename", url: "https://cdn.example.test/assets/avatars/user-1/old.exe"},
		{name: "empty filename", url: "https://cdn.example.test/assets/avatars/user-1/"},
		{name: "filename without extension", url: "https://cdn.example.test/assets/avatars/user-1/old"},
		{name: "traversal filename", url: "https://cdn.example.test/assets/avatars/user-1/old..webp"},
		{name: "unsafe user character", url: "https://cdn.example.test/assets/avatars/user%201/old.webp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeAvatarS3Client{}
			storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", nil)

			if err := storage.DeleteAvatarByURL(context.Background(), tt.url); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if client.deleteInput != nil {
				t.Fatalf("deleted unsafe URL: %#v", client.deleteInput)
			}
		})
	}
}

func TestS3AvatarStorage_DeleteAvatarByURLDeletesValidGeneratedURL(t *testing.T) {
	client := &fakeAvatarS3Client{}
	storage := NewS3AvatarStorage(client, "avatar-bucket", "https://cdn.example.test/assets", nil)

	if err := storage.DeleteAvatarByURL(context.Background(), "https://cdn.example.test/assets/avatars/user-1/old.webp"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.deleteInput == nil {
		t.Fatalf("DeleteObject was not called")
	}
	if *client.deleteInput.Key != "avatars/user-1/old.webp" {
		t.Fatalf("key = %q", *client.deleteInput.Key)
	}
}
