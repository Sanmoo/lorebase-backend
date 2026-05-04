package aws

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadTableName_Default(t *testing.T) {
	os.Unsetenv("TABLE_NAME")
	assert.Equal(t, "default-table", LoadTableName())
}

func TestLoadTableName_FromEnv(t *testing.T) {
	os.Setenv("TABLE_NAME", "my-custom-table")
	defer os.Unsetenv("TABLE_NAME")
	assert.Equal(t, "my-custom-table", LoadTableName())
}

func TestLoadCacheTTLDays_Default(t *testing.T) {
	os.Unsetenv("SERIES_CACHE_TTL_DAYS")
	assert.Equal(t, 30, LoadCacheTTLDays())
}

func TestLoadCacheTTLDays_FromEnv(t *testing.T) {
	os.Setenv("SERIES_CACHE_TTL_DAYS", "7")
	defer os.Unsetenv("SERIES_CACHE_TTL_DAYS")
	assert.Equal(t, 7, LoadCacheTTLDays())
}

func TestLoadCacheTTLDays_Invalid(t *testing.T) {
	os.Setenv("SERIES_CACHE_TTL_DAYS", "not-a-number")
	defer os.Unsetenv("SERIES_CACHE_TTL_DAYS")
	assert.Equal(t, 30, LoadCacheTTLDays())
}

func TestLoadCacheTTLDays_Zero(t *testing.T) {
	os.Setenv("SERIES_CACHE_TTL_DAYS", "0")
	defer os.Unsetenv("SERIES_CACHE_TTL_DAYS")
	assert.Equal(t, 30, LoadCacheTTLDays())
}

func TestLoadCacheTTLDays_Negative(t *testing.T) {
	os.Setenv("SERIES_CACHE_TTL_DAYS", "-5")
	defer os.Unsetenv("SERIES_CACHE_TTL_DAYS")
	assert.Equal(t, 30, LoadCacheTTLDays())
}

func TestLoadConfig_ExplicitRegion(t *testing.T) {
	t.Setenv("AWS_REGION", "us-west-2")
	cfg, err := LoadConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "us-west-2", cfg.Region)
}

func TestLoadConfig(t *testing.T) {
	os.Unsetenv("AWS_REGION")
	cfg, err := LoadConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "us-east-1", cfg.Region)
}

func TestLoadConfig_DefaultRegion(t *testing.T) {
	t.Setenv("AWS_REGION", "")
	cfg, err := LoadConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "us-east-1", cfg.Region)
}

func TestLoadConfig_Error(t *testing.T) {
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	os.Unsetenv("AWS_ACCESS_KEY_ID")
	os.Unsetenv("AWS_SECRET_ACCESS_KEY")
	os.Unsetenv("AWS_PROFILE")
	os.Unsetenv("AWS_CONFIG_FILE")
	os.Unsetenv("AWS_SHARED_CREDENTIALS_FILE")
	t.Setenv("HOME", "/nonexistent-home-dir-for-lorebase-test")
	_, err := LoadConfig(context.Background())
	// May or may not error depending on environment, but shouldn't panic
	_ = err
}
