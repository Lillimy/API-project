package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"assignment-2/internal/utility/constants"
)

var ErrAPIKeyNotFound = errors.New("api key not found")
var ErrNotFound = errors.New("not found")

// APIKey represents a stored client API key used for authentication.
type APIKey struct {
	Key       string    `firestore:"key"`
	Name      string    `firestore:"name"`
	Email     string    `firestore:"email"`
	CreatedAt time.Time `firestore:"createdAt"`
}

// AuthRepository handles persistence of API keys in Firestore.
type AuthRepository struct {
	Client *firestore.Client
}

// NewAuthRepository creates a new authentication repository.
func NewAuthRepository(client *firestore.Client) *AuthRepository {
	return &AuthRepository{Client: client}
}

// CreateKey stores a newly generated API key in Firestore.
func (r *AuthRepository) CreateKey(ctx context.Context, key APIKey) error {
	if r.Client == nil {
		log.Printf("auth repository: firestore client is nil")
		return errors.New("firestore client is nil")
	}

	_, err := r.Client.Collection(constants.AuthCollection).Doc(key.Key).Set(ctx, key)
	if err != nil {
		log.Printf("auth repository: failed to create API key for email=%s: %v", key.Email, err)
		return err
	}

	return nil
}

// GetKey retrieves an API key document from Firestore.
// ErrAPIKeyNotFound is returned if the key does not exist.
func (r *AuthRepository) GetKey(ctx context.Context, key string) (*APIKey, error) {
	if r.Client == nil {
		log.Printf("auth repository: firestore client is nil")
		return nil, errors.New("firestore client is nil")
	}

	doc, err := r.Client.Collection(constants.AuthCollection).Doc(key).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrAPIKeyNotFound
		}

		log.Printf("auth repository: failed to fetch API key=%s: %v", key, err)
		return nil, err
	}

	var apiKey APIKey
	if err := doc.DataTo(&apiKey); err != nil {
		log.Printf("auth repository: failed to decode API key document for key=%s: %v", key, err)
		return nil, err
	}

	return &apiKey, nil
}

// DeleteKey removes an API key from Firestore.
func (r *AuthRepository) DeleteKey(ctx context.Context, key string) error {
	if r.Client == nil {
		log.Printf("auth repository: firestore client is nil")
		return errors.New("firestore client is nil")
	}

	_, err := r.Client.Collection(constants.AuthCollection).Doc(key).Delete(ctx)
	if err != nil {
		log.Printf("auth repository: failed to delete API key=%s: %v", key, err)
		return err
	}

	return nil
}
