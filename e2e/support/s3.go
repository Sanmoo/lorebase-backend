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
	region        string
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
		region:        cfg.AWSRegion,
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
		if obj.Bucket != h.bucket {
			cleanupErr = fmt.Errorf("refusing to delete from unexpected bucket %q", obj.Bucket)
			continue
		}
		if !strings.HasPrefix(obj.Key, "avatars/") {
			cleanupErr = fmt.Errorf("refusing to delete unexpected avatar key %q", obj.Key)
			continue
		}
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

	var key string
	if h.publicBaseURL != "" {
		prefix := h.publicBaseURL + "/"
		if !strings.HasPrefix(avatarURL, prefix) {
			return "", fmt.Errorf("avatarUrl %q does not match E2E_AVATAR_PUBLIC_BASE_URL", avatarURL)
		}
		key = strings.TrimPrefix(avatarURL, prefix)
	} else {
		parsed, err := url.Parse(avatarURL)
		if err != nil {
			return "", fmt.Errorf("failed to parse avatarUrl %q: %w", avatarURL, err)
		}
		if parsed.Scheme != "https" {
			return "", fmt.Errorf("refusing to clean non-https avatarUrl %q", avatarURL)
		}
		path := strings.TrimPrefix(parsed.EscapedPath(), "/")
		virtualHostedS3Host := h.bucket + ".s3." + h.region + ".amazonaws.com"
		globalVirtualHostedS3Host := h.bucket + ".s3.amazonaws.com"
		pathStyleS3Host := "s3." + h.region + ".amazonaws.com"
		globalPathStyleS3Host := "s3.amazonaws.com"
		switch parsed.Host {
		case virtualHostedS3Host, globalVirtualHostedS3Host:
			key = path
		case pathStyleS3Host, globalPathStyleS3Host:
			bucketPrefix := h.bucket + "/"
			if !strings.HasPrefix(path, bucketPrefix) {
				return "", fmt.Errorf("avatarUrl %q does not reference configured bucket", avatarURL)
			}
			key = strings.TrimPrefix(path, bucketPrefix)
		default:
			return "", fmt.Errorf("avatarUrl %q is not from configured S3 bucket/base URL", avatarURL)
		}
	}

	unescapedKey, err := url.PathUnescape(key)
	if err != nil {
		return "", fmt.Errorf("failed to unescape avatar key %q: %w", key, err)
	}
	if !strings.HasPrefix(unescapedKey, "avatars/") {
		return "", fmt.Errorf("refusing to clean unexpected avatar key %q", unescapedKey)
	}
	return unescapedKey, nil
}
