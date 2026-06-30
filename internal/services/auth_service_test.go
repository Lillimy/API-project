package services

import (
	"context"
	"testing"

	"assignment-2/internal/repository"
)

// fakeAuthRepo mocks repository behavior for auth service tests
type fakeAuthRepo struct {
	createErr error
	getErr    error
	deleteErr error
	lastKey   repository.APIKey
}

// Stores the last created key and returns configured error
func (f *fakeAuthRepo) CreateKey(ctx context.Context, key repository.APIKey) error {
	f.lastKey = key
	return f.createErr
}

// Returns configured key lookup result
func (f *fakeAuthRepo) GetKey(ctx context.Context, key string) (*repository.APIKey, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return &repository.APIKey{Key: key}, nil
}

// Returns configured delete result
func (f *fakeAuthRepo) DeleteKey(ctx context.Context, key string) error {
	return f.deleteErr
}

/*
TestAuthService_Register verifies:
- a key is generated
- user fields are preserved
- repository CreateKey is called
*/
func TestAuthService_Register(t *testing.T) {
	repo := &fakeAuthRepo{}
	service := NewAuthService(repo)

	got, err := service.Register(context.Background(), "client-a", "a@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Validate generated key and stored fields
	if got.Key == "" {
		t.Fatalf("expected non-empty key")
	}
	if got.Name != "client-a" {
		t.Fatalf("got name %q want client-a", got.Name)
	}
	if repo.lastKey.Key == "" {
		t.Fatalf("expected CreateKey to be called")
	}
}

/*
TestAuthService_Validate verifies:
- valid keys pass
- invalid keys return an error
*/
func TestAuthService_Validate(t *testing.T) {
	tests := []struct {
		name    string
		getErr  error
		wantErr bool
	}{
		{name: "valid key", wantErr: false},
		{name: "invalid key", getErr: repository.ErrAPIKeyNotFound, wantErr: true},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewAuthService(&fakeAuthRepo{getErr: tt.getErr})
			err := service.Validate(context.Background(), "some-key")

			// Validate expected error behavior
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

/*
TestAuthService_Delete verifies:
- successful deletion
- error propagation on delete failure
*/
func TestAuthService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		deleteErr error
		wantErr   bool
	}{
		{name: "success", wantErr: false},
		{name: "delete fails", deleteErr: repository.ErrAPIKeyNotFound, wantErr: true},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewAuthService(&fakeAuthRepo{deleteErr: tt.deleteErr})
			err := service.Delete(context.Background(), "some-key")

			// Validate expected error behavior
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
