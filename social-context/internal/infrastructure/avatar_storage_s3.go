package infrastructure

import (
	"context"
	"fmt"
	"path"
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

type S3AvatarStorageConfig struct {
	BucketName       string
	PublicBaseURL    string
	IDGenerator      func() string
	UsePublicReadACL bool
}

type S3AvatarStorage struct {
	client           S3AvatarClient
	bucketName       string
	publicBaseURL    string
	idGenerator      func() string
	usePublicReadACL bool
}

func NewS3AvatarStorage(client S3AvatarClient, config S3AvatarStorageConfig) ports.AvatarStorage {
	idGenerator := config.IDGenerator
	if idGenerator == nil {
		idGenerator = func() string { return uuid.New().String() }
	}

	return &S3AvatarStorage{
		client:           client,
		bucketName:       config.BucketName,
		publicBaseURL:    strings.TrimRight(config.PublicBaseURL, "/"),
		idGenerator:      idGenerator,
		usePublicReadACL: config.UsePublicReadACL,
	}
}

func (s *S3AvatarStorage) SaveAvatar(ctx context.Context, input ports.SaveAvatarInput) (*ports.SaveAvatarOutput, error) {
	key := path.Join("avatars", input.UserId.String(), s.idGenerator()+normalizeAvatarExtension(input.Extension))
	putInput := &s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(key),
		Body:          input.Content,
		ContentType:   aws.String(input.ContentType),
		ContentLength: aws.Int64(input.Size),
	}
	if s.usePublicReadACL {
		putInput.ACL = types.ObjectCannedACLPublicRead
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
	if key == "" {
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

func normalizeAvatarExtension(extension string) string {
	extension = strings.TrimSpace(extension)
	if extension == "" {
		return ""
	}
	if strings.HasPrefix(extension, ".") {
		return extension
	}
	return "." + extension
}
