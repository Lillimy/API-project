package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"assignment-2/internal/repository"
)

// AuthRepository defines required persistence operations for API keys
type AuthRepository interface {
	CreateKey(ctx context.Context, key repository.APIKey) error
	GetKey(ctx context.Context, key string) (*repository.APIKey, error)
	DeleteKey(ctx context.Context, key string) error
}

// AuthService handles API key lifecycle operations
type AuthService struct {
	Repo AuthRepository
}

/*
NewAuthService creates a new AuthService with the given repository
*/
func NewAuthService(repo AuthRepository) *AuthService {
	return &AuthService{Repo: repo}
}

/*
GenerateAPIKey creates a random API key with a fixed prefix
*/
func (s *AuthService) GenerateAPIKey() (string, error) {
	bytes := make([]byte, 16)

	// Generate secure random bytes
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return "sk-envdash-" + hex.EncodeToString(bytes), nil
}

/*
Register creates and stores a new API key for a user

Steps:
- generate key
- build APIKey object
- persist via repository
*/
func (s *AuthService) Register(ctx context.Context, name, email string) (*repository.APIKey, error) {
	// Ensure repository is configured
	if s.Repo == nil {
		return nil, errors.New("auth repository is nil")
	}

	key, err := s.GenerateAPIKey()
	if err != nil {
		return nil, err
	}

	apiKey := repository.APIKey{
		Key:       key,
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
	}

	// Store API key
	if err := s.Repo.CreateKey(ctx, apiKey); err != nil {
		return nil, err
	}

	return &apiKey, nil
}

/*
Validate checks if an API key exists

Returns repository error if not found or invalid
*/
func (s *AuthService) Validate(ctx context.Context, key string) error {
	// Ensure repository is configured
	if s.Repo == nil {
		return errors.New("auth repository is nil")
	}

	_, err := s.Repo.GetKey(ctx, key)
	return err
}

/*
Delete removes an API key

Returns error if key does not exist
*/
func (s *AuthService) Delete(ctx context.Context, key string) error {
	// Ensure repository is configured
	if s.Repo == nil {
		return errors.New("auth repository is nil")
	}

	return s.Repo.DeleteKey(ctx, key)
}
