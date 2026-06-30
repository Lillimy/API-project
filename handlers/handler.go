package handlers

import (
	"assignment-2/internal/repository"
	"assignment-2/internal/utility/structs"
	"context"

	"cloud.google.com/go/firestore"
)

// DashboardService interface for testing
type DashboardService interface {
	GetDashboard(ctx context.Context, id string) (*structs.DashboardResponse, error)
}

// AuthService interface for testing
type AuthService interface {
	Register(ctx context.Context, name, email string) (*repository.APIKey, error)
	Validate(ctx context.Context, key string) error
	Delete(ctx context.Context, key string) error
}

// RegistrationService interface for testing
type RegistrationService interface {
	Create(ctx context.Context, reg structs.Registration) (string, string, error)
	Get(ctx context.Context, id string) (*structs.Registration, error)
	List(ctx context.Context) ([]structs.Registration, error)
	Replace(ctx context.Context, id string, reg structs.Registration) error
	Delete(ctx context.Context, id string) error
	Head(ctx context.Context) (int, error)
}

// Handler holds shared dependencies
type Handler struct {
	Client              *firestore.Client
	DashboardService    DashboardService
	AuthService         AuthService
	RegistrationService RegistrationService
}
