module github.com/lorebase/lorebase-backend/social-context

go 1.26.1

require (
	github.com/aws/aws-lambda-go v1.54.0
	github.com/aws/aws-sdk-go-v2 v1.41.7
	github.com/aws/aws-sdk-go-v2/config v1.32.16
	github.com/aws/aws-sdk-go-v2/credentials v1.19.15
	github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue v1.15.12
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.57.3
	github.com/google/uuid v1.6.0
	github.com/lorebase/lorebase-backend/shared v0.0.0
)

replace github.com/lorebase/lorebase-backend/shared => ../shared
