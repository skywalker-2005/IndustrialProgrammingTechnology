package notes_test

import (
	"context"
	"os"
	"testing"

	"example.com/pz8-mongo/internal/db"
	"example.com/pz8-mongo/internal/notes"
)

func TestCreateAndGet(t *testing.T) {
	ctx := context.Background()
	deps, err := db.ConnectMongo(ctx, os.Getenv("MONGO_URI"), "pz8_test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { deps.Client.Disconnect(ctx) })

	r, err := notes.NewRepo(deps.Database)
	if err != nil {
		t.Fatal(err)
	}

	created, err := r.Create(ctx, "T1", "C1")
	if err != nil {
		t.Fatal(err)
	}

	got, err := r.ByID(ctx, created.ID.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T1" {
		t.Fatalf("want T1 got %s", got.Title)
	}
}