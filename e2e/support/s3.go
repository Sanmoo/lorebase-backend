package support

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Helper struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
}

func NewS3Helper(cfg *Config) *S3Helper {
	if cfg.AvatarBucketName == "" {
		return &S3Helper{}
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(cfg.AWSRegion))
	if err != nil {
		panic("failed to load AWS config for S3: " + err.Error())
	}

	return &S3Helper{
		client:        s3.NewFromConfig(awsCfg),
		bucket:        cfg.AvatarBucketName,
		publicBaseURL: strings.TrimRight(cfg.AvatarPublicBaseURL, "/"),
	}
}

func (h *S3Helper) TrackAvatarURL(state *TestState, avatarURL string) error {
	if avatarURL == "" {
		return nil
	}
	key, err := h.KeyFromAvatarURL(avatarURL)
	if err != nil {
		return err
	}
	state.TrackS3Cleanup(h.bucket, key)
	return nil
}

func (h *S3Helper) Cleanup(ctx context.Context, objects []S3CleanupObject) error {
	if h.client == nil || h.bucket == "" {
		return nil
	}
	var cleanupErr error
	seen := map[string]bool{}
	for _, obj := range objects {
		if obj.Bucket == "" || obj.Key == "" {
			continue
		}
		id := obj.Bucket + "/" + obj.Key
		if seen[id] {
			continue
		}
		seen[id] = true
		_, err := h.client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(obj.Bucket),
			Key:    aws.String(obj.Key),
		})
		if err != nil {
			cleanupErr = fmt.Errorf("failed to delete s3://%s/%s: %w", obj.Bucket, obj.Key, err)
		}
	}
	return cleanupErr
}

func (h *S3Helper) KeyFromAvatarURL(avatarURL string) (string, error) {
	if h.bucket == "" {
		return "", fmt.Errorf("E2E_AVATAR_BUCKET_NAME must be set to clean avatar uploads")
	}
	if h.publicBaseURL != "" {
		prefix := h.publicBaseURL + "/"
		if strings.HasPrefix(avatarURL, prefix) {
			return strings.TrimPrefix(avatarURL, prefix), nil
		}
	}

	parsed, err := url.Parse(avatarURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse avatarUrl %q: %w", avatarURL, err)
	}
	path := strings.TrimPrefix(parsed.EscapedPath(), "/")
	if path == "" {
		return "", fmt.Errorf("avatarUrl %q has no object key", avatarURL)
	}
	unescapedPath, err := url.PathUnescape(path)
	if err != nil {
		return "", fmt.Errorf("failed to unescape avatarUrl path %q: %w", avatarURL, err)
	}
	bucketPrefix := h.bucket + "/"
	if strings.HasPrefix(unescapedPath, bucketPrefix) {
		return strings.TrimPrefix(unescapedPath, bucketPrefix), nil
	}
	return unescapedPath, nil
}
