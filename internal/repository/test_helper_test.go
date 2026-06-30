package repository

import (
	"context"
	"os"
	"testing"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

/*
setupFirestoreTestClient creates a Firestore client for tests.

Skips tests if the emulator is not configured.
*/
func setupFirestoreTestClient(t *testing.T) *firestore.Client {
	t.Helper()

	// Skip if emulator is not running
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST not set; skipping Firestore integration test")
	}

	client, err := firestore.NewClient(context.Background(), "assignment-2-test")
	if err != nil {
		t.Fatalf("failed to create Firestore test client: %v", err)
	}

	return client
}

/*
cleanupCollection removes all documents in a collection.

Used to ensure a clean state before tests.
*/
func cleanupCollection(t *testing.T, client *firestore.Client, collection string) {
	t.Helper()

	ctx := context.Background()
	iter := client.Collection(collection).Documents(ctx)
	defer iter.Stop()

	// Iterate and delete all documents
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatalf("failed to iterate collection %q: %v", collection, err)
		}
		if _, err := doc.Ref.Delete(ctx); err != nil {
			t.Fatalf("failed to delete doc %q from %q: %v", doc.Ref.ID, collection, err)
		}
	}
}
