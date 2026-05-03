package middleware

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestExtractAuth_MissingHeader(t *testing.T) {
	request := events.APIGatewayProxyRequest{Headers: map[string]string{}}
	_, _, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing authorization header")
}

func TestExtractAuth_BearerPrefix(t *testing.T) {
	request := events.APIGatewayProxyRequest{
		Headers: map[string]string{"Authorization": "Bearer some-token"},
	}
	userID, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid token")
	assert.Empty(t, tokenString)
	assert.Empty(t, userID)
}

func TestExtractAuth_LowercaseHeader(t *testing.T) {
	request := events.APIGatewayProxyRequest{
		Headers: map[string]string{"authorization": "Bearer token123"},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}

func TestExtractAuth_LowercaseBearer(t *testing.T) {
	request := events.APIGatewayProxyRequest{
		Headers: map[string]string{"Authorization": "bearer my-token"},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}

func TestExtractAuth_EmptyToken(t *testing.T) {
	request := events.APIGatewayProxyRequest{
		Headers: map[string]string{"Authorization": "Bearer "},
	}
	_, tokenString, err := ExtractAuth(request)
	assert.Error(t, err)
	assert.Empty(t, tokenString)
}
