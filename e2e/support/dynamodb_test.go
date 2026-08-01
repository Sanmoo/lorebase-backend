package support

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/lorebase/lorebase-backend/e2e/testdata"
)

func isLocalDynamoAvailable(ctx context.Context, d *DynamoHelper) bool {
	timeoutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := d.ensureClient(); err != nil {
		return false
	}
	_, err := d.client.ListTables(timeoutCtx, &dynamodb.ListTablesInput{})
	return err == nil
}

func TestSeedGameAndClearGameCatalog(t *testing.T) {
	cfg := &Config{
		GameTableName:  "game-catalog-local",
		AWSRegion:      "us-east-1",
		DynamoEndpoint: "http://localhost:8000",
	}
	d := NewDynamoHelper(cfg)

	ctx := context.Background()

	// Skip if DynamoDB Local is not available (same convention as the service
	// integration tests). This test exercises local seed/cleanup helpers and
	// must not fail QA E2E runs, which target AWS.
	if os.Getenv("FORCE_DYNAMODB_LOCAL") == "" && !isLocalDynamoAvailable(ctx, d) {
		t.Skip("DynamoDB Local is not available. Set FORCE_DYNAMODB_LOCAL=1 to force run or start DynamoDB Local on port 8000")
	}

	if err := d.ClearGameCatalog(ctx); err != nil {
		t.Fatalf("ClearGameCatalog precondition failed: %v", err)
	}

	g := testdata.TestGames[0] // "The Legend of Zelda: Breath of the Wild"
	if err := d.SeedGame(ctx, g); err != nil {
		t.Fatalf("SeedGame failed: %v", err)
	}

	item, err := d.GetGame(ctx, g.GameID)
	if err != nil {
		t.Fatalf("GetGame failed: %v", err)
	}
	if item["title"] != g.Title {
		t.Errorf("expected title %q, got %q", g.Title, item["title"])
	}
	if !strings.HasPrefix(item["PK"].(string), "GAME#") {
		t.Errorf("expected PK prefix 'GAME#', got %q", item["PK"])
	}
	if item["SK"] != "META#"+g.GameID {
		t.Errorf("expected SK %q, got %q", "META#"+g.GameID, item["SK"])
	}
	if !strings.HasPrefix(item["GSI1PK"].(string), "GENRE#") {
		t.Errorf("expected GSI1PK prefix 'GENRE#', got %q", item["GSI1PK"])
	}
	if !strings.HasPrefix(item["GSI2PK"].(string), "TITLE_PREFIX#") {
		t.Errorf("expected GSI2PK prefix 'TITLE_PREFIX#', got %q", item["GSI2PK"])
	}
	if !strings.HasPrefix(item["GSI3PK"].(string), "PLATFORM#") {
		t.Errorf("expected GSI3PK prefix 'PLATFORM#', got %q", item["GSI3PK"])
	}
	if !strings.HasPrefix(item["coverUrl"].(string), "https://") {
		t.Errorf("expected coverUrl to be set, got %q", item["coverUrl"])
	}

	if err := d.ClearGameCatalog(ctx); err != nil {
		t.Fatalf("ClearGameCatalog teardown failed: %v", err)
	}
	if _, err := d.GetGame(ctx, g.GameID); err == nil {
		t.Error("expected GetGame to fail after ClearGameCatalog, got nil")
	}
}
