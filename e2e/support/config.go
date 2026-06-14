package support

import (
	"fmt"
	"os"
)

type Config struct {
	Environment         string
	BFFBaseURL          string
	CognitoPoolID       string
	CognitoClientID     string
	CognitoUsername     string
	CognitoPassword     string
	CognitoUsername2    string
	CognitoPassword2    string
	DynamoEndpoint      string
	SeriesTableName     string
	MovieTableName      string
	GameTableName       string
	TrackingTableName   string
	SocialTableName     string
	AvatarBucketName    string
	AvatarPublicBaseURL string
	AWSRegion           string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		Environment:         getEnv("E2E_ENVIRONMENT", "local"),
		BFFBaseURL:          getEnv("E2E_BFF_BASE_URL", "http://localhost:3003"),
		CognitoPoolID:       requireEnv("E2E_COGNITO_POOL_ID"),
		CognitoClientID:     requireEnv("E2E_COGNITO_CLIENT_ID"),
		CognitoUsername:     requireEnv("E2E_COGNITO_USERNAME"),
		CognitoPassword:     requireEnv("E2E_COGNITO_PASSWORD"),
		CognitoUsername2:    os.Getenv("E2E_COGNITO_USERNAME_2"),
		CognitoPassword2:    os.Getenv("E2E_COGNITO_PASSWORD_2"),
		DynamoEndpoint:      os.Getenv("E2E_DYNAMODB_ENDPOINT"),
		SeriesTableName:     getEnv("E2E_SERIES_TABLE_NAME", "series-catalog-local"),
		MovieTableName:      getEnv("E2E_MOVIE_TABLE_NAME", "movie-catalog-local"),
		GameTableName:       getEnv("E2E_GAME_TABLE_NAME", "game-catalog-local"),
		TrackingTableName:   getEnv("E2E_TRACKING_TABLE_NAME", "user-tracking-local"),
		SocialTableName:     getEnv("E2E_SOCIAL_TABLE_NAME", "social-context-local"),
		AvatarBucketName:    os.Getenv("E2E_AVATAR_BUCKET_NAME"),
		AvatarPublicBaseURL: os.Getenv("E2E_AVATAR_PUBLIC_BASE_URL"),
		AWSRegion:           getEnv("E2E_AWS_REGION", "us-east-1"),
	}

	for _, field := range cfg.requiredFields() {
		if field.value == "" {
			return nil, fmt.Errorf("required env var %s is not set", field.name)
		}
	}

	return cfg, nil
}

func (c *Config) requiredFields() []struct{ name, value string } {
	return []struct{ name, value string }{
		{"E2E_COGNITO_POOL_ID", c.CognitoPoolID},
		{"E2E_COGNITO_CLIENT_ID", c.CognitoClientID},
		{"E2E_COGNITO_USERNAME", c.CognitoUsername},
		{"E2E_COGNITO_PASSWORD", c.CognitoPassword},
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %s is not set", key))
	}
	return v
}
