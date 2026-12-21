package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
)

func TestPostgresCreateUpdateList(t *testing.T) {
	databaseURL := os.Getenv(constants.EnvDatabaseURL)
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}

	ctx := context.Background()
	if err := Migrate(ctx, databaseURL); err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}

	store, err := Open(ctx, databaseURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	defer store.Close()

	created, err := store.Create(ctx, "integration title", "integration body")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("expected generated id")
	}

	title := "updated title"
	updated, err := store.Update(ctx, created.ID, &title, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != title {
		t.Fatalf("title = %q", updated.Title)
	}
	if updated.Body != "integration body" {
		t.Fatalf("body = %q", updated.Body)
	}

	listed, err := store.List(ctx, constants.DefaultListLimit, constants.DefaultListOffset)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, note := range listed {
		if note.ID == created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("created note missing from list")
	}

	_, err = store.Update(ctx, "11111111-1111-1111-1111-111111111111", &title, nil)
	if !errs.IsNotFound(err) {
		t.Fatalf("got %v, want not found", err)
	}
}
