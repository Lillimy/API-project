package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"assignment-2/internal/utility/constants"
)

/*
TestAuthRepository_CRUD verifies:
- creating an API key
- retrieving the key
- deleting the key
- ensuring deleted keys are not found
*/
func TestAuthRepository_CRUD(t *testing.T) {
	client := setupFirestoreTestClient(t)
	defer client.Close()

	// Ensure test collection is clean
	cleanupCollection(t, client, constants.AuthCollection)

	repo := NewAuthRepository(client)
	ctx := context.Background()

	// Test data
	key := APIKey{
		Key:       "sk-envdash-test-key",
		Name:      "test-client",
		Email:     "test@example.com",
		CreatedAt: time.Now(),
	}

	t.Run("create key", func(t *testing.T) {
		if err := repo.CreateKey(ctx, key); err != nil {
			t.Fatalf("CreateKey failed: %v", err)
		}
	})

	t.Run("get key", func(t *testing.T) {
		got, err := repo.GetKey(ctx, key.Key)

		// Unexpected error
		if err != nil {
			t.Fatalf("GetKey failed: %v", err)
		}

		// Validate stored fields
		if got.Key != key.Key {
			t.Fatalf("got key %q want %q", got.Key, key.Key)
		}
		if got.Name != key.Name {
			t.Fatalf("got name %q want %q", got.Name, key.Name)
		}
		if got.Email != key.Email {
			t.Fatalf("got email %q want %q", got.Email, key.Email)
		}
	})

	t.Run("delete key", func(t *testing.T) {
		if err := repo.DeleteKey(ctx, key.Key); err != nil {
			t.Fatalf("DeleteKey failed: %v", err)
		}
	})

	t.Run("get deleted key returns not found", func(t *testing.T) {
		_, err := repo.GetKey(ctx, key.Key)

		// Expect error after deletion
		if err == nil {
			t.Fatalf("expected error, got nil")
		}

		// Validate correct error type
		if !errors.Is(err, ErrAPIKeyNotFound) {
			t.Fatalf("got err %v want ErrAPIKeyNotFound", err)
		}
	})
}
