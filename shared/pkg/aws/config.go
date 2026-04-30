package aws

import (
	"context"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

type Config struct {
	Region    string
	TableName string
}

func LoadConfig(ctx context.Context) (aws.Config, error) {
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
	)
	if err != nil {
		return aws.Config{}, err
	}

	return cfg, nil
}

func LoadTableName() string {
	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		return "default-table"
	}
	return tableName
}

func LoadCacheTTLDays() int {
	daysStr := os.Getenv("SERIES_CACHE_TTL_DAYS")
	if daysStr == "" {
		return 30
	}
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 {
		return 30
	}
	return days
}
