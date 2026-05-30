package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type S3AvatarClient interface {
	PutObject(ctx context.Context, input *s3.PutObjectInput, opts ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	DeleteObject(ctx context.Context, input *s3.DeleteObjectInput, opts ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

type S3AvatarStorage struct {
	client        S3AvatarClient
	bucketName    string
	publicBaseURL string
	idGenerator   func() string
}

func NewS3AvatarStorage(client S3AvatarClient, bucket string, publicBaseURL string, idGenerator func() string) *S3AvatarStorage {
	if idGenerator == nil {
		idGenerator = func() string { return uuid.New().String() }
	}

	return &S3AvatarStorage{
		client:        client,
		bucketName:    bucket,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
		idGenerator:   idGenerator,
	}
}

func (s *S3AvatarStorage) SaveAvatar(ctx context.Context, input ports.SaveAvatarInput) (*ports.SaveAvatarOutput, error) {
	userID := input.UserId.String()
	if !isSafeAvatarUserID(userID) {
		return nil, fmt.Errorf("save avatar: invalid user id")
	}
	extension, ok := normalizeAllowedAvatarExtension(input.Extension)
	if !ok {
		return nil, fmt.Errorf("save avatar: invalid extension")
	}

	key := "avatars/" + userID + "/" + s.idGenerator() + extension
	putInput := &s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(key),
		Body:          input.Content,
		ContentType:   aws.String(input.ContentType),
		ContentLength: aws.Int64(input.Size),
		ACL:           types.ObjectCannedACLPublicRead,
	}

	if _, err := s.client.PutObject(ctx, putInput); err != nil {
		return nil, fmt.Errorf("save avatar: %w", err)
	}

	return &ports.SaveAvatarOutput{
		URL: s.publicURLForKey(key),
		Key: key,
	}, nil
}

func (s *S3AvatarStorage) DeleteAvatarByURL(ctx context.Context, avatarURL string) error {
	prefix := s.publicBaseURL + "/"
	if !strings.HasPrefix(avatarURL, prefix) {
		return nil
	}

	key := strings.TrimPrefix(avatarURL, prefix)
	if !isSafeGeneratedAvatarKey(key) {
		return nil
	}

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete avatar: %w", err)
	}
	return nil
}

func (s *S3AvatarStorage) publicURLForKey(key string) string {
	return s.publicBaseURL + "/" + key
}

func normalizeAllowedAvatarExtension(extension string) (string, bool) {
	extension = strings.ToLower(strings.TrimSpace(extension))
	if extension == "" {
		return "", false
	}
	if !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}
	switch extension {
	case ".jpg", ".jpeg", ".png", ".webp":
		return extension, true
	default:
		return "", false
	}
}

func isSafeGeneratedAvatarKey(key string) bool {
	parts := strings.Split(key, "/")
	if len(parts) != 3 || parts[0] != "avatars" || !isSafeAvatarUserID(parts[1]) || !isSafeAvatarFilename(parts[2]) {
		return false
	}
	return true
}

func isSafeAvatarFilename(filename string) bool {
	if filename == "" || strings.ContainsAny(filename, `/\\`) || strings.Contains(filename, "..") {
		return false
	}
	dot := strings.LastIndex(filename, ".")
	if dot < 0 {
		return false
	}
	_, ok := normalizeAllowedAvatarExtension(filename[dot:])
	return ok
}

func isSafeAvatarUserID(userID string) bool {
	if userID == "" || strings.Contains(userID, "..") {
		return false
	}
	for _, r := range userID {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			continue
		}
		switch r {
		case '_', '-', '.', ':', '@':
			continue
		default:
			return false
		}
	}
	return true
}
