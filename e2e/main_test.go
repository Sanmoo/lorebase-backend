package e2e

import (
	"context"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/lorebase/lorebase-backend/e2e/steps"
	"github.com/lorebase/lorebase-backend/e2e/support"
)

var testState *support.TestState

func TestE2E(t *testing.T) {
	if os.Getenv("E2E_COGNITO_USERNAME") == "" || os.Getenv("E2E_COGNITO_PASSWORD") == "" {
		t.Skip("E2E_COGNITO_USERNAME and E2E_COGNITO_PASSWORD must be set")
	}

	cfg, err := support.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	auth := support.NewAuthManager(cfg)
	httpClient := support.NewHTTPClient(cfg, auth)
	dynamo := support.NewDynamoHelper(cfg)
	s3Helper := support.NewS3Helper(cfg)
	testState = support.NewTestState()

	suite := godog.TestSuite{
		TestSuiteInitializer: func(ctx *godog.TestSuiteContext) {
			ctx.BeforeSuite(func() {
				if err := auth.Authenticate(); err != nil {
					panic("failed to authenticate: " + err.Error())
				}
				dynamo.ClearUserTracking(context.Background(), auth.UserID())
				if err := dynamo.ClearMovieCatalog(context.Background()); err != nil {
					panic("failed to clear movie catalog: " + err.Error())
				}
			})
		},
		ScenarioInitializer: func(ctx *godog.ScenarioContext) {
			steps.RegisterCommonSteps(ctx, testState, httpClient, dynamo, s3Helper)
			steps.RegisterHTTPSteps(ctx, testState, httpClient)
			steps.RegisterSocialSteps(ctx, testState, httpClient, dynamo, auth, s3Helper)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features/"},
			Tags:     godogTags(cfg),
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run e2e tests")
	}
}

func godogTags(cfg *support.Config) string {
	if tags := os.Getenv("GODOG_TAGS"); tags != "" {
		return tags
	}
	if cfg.Environment == "local" {
		return "~@aws-only"
	}
	return ""
}
