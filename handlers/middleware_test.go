package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/repository"
)

/*
fakeMiddlewareAuthService mocks only the Validate behavior
used by the auth middleware.
*/
type fakeMiddlewareAuthService struct {
	validateErr error
}

func (f *fakeMiddlewareAuthService) Register(ctx context.Context, name, email string) (*repository.APIKey, error) {
	return nil, nil
}

// Returns configured validation result */
func (f *fakeMiddlewareAuthService) Validate(ctx context.Context, key string) error {
	return f.validateErr
}

func (f *fakeMiddlewareAuthService) Delete(ctx context.Context, key string) error {
	return nil
}

/*
TestAuthMiddleware verifies:
- Missing API key → 401
- Invalid key → 403
- Internal validation error → 500
- Valid key → next handler is called
*/
func TestAuthMiddleware(t *testing.T) {
	tests := []struct {
		name        string
		apiKey      string
		validateErr error
		wantStatus  int
		wantNext    bool
	}{
		{
			name:        "missing api key",
			apiKey:      "",
			validateErr: nil,
			wantStatus:  http.StatusUnauthorized,
			wantNext:    false,
		},
		{
			name:        "invalid api key",
			apiKey:      "bad-key",
			validateErr: repository.ErrAPIKeyNotFound,
			wantStatus:  http.StatusForbidden,
			wantNext:    false,
		},
		{
			name:        "validation error",
			apiKey:      "bad-key",
			validateErr: errors.New("boom"),
			wantStatus:  http.StatusInternalServerError,
			wantNext:    false,
		},
		{
			name:        "valid api key",
			apiKey:      "good-key",
			validateErr: nil,
			wantStatus:  http.StatusOK,
			wantNext:    true,
		},
	}
	// Run table-driven test cases
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false

			// Mock next handler
			next := func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			}

			h := &Handler{
				AuthService: &fakeMiddlewareAuthService{
					validateErr: tt.validateErr,
				},
			}

			// Create request with optional API key header
			req := httptest.NewRequest(http.MethodGet, "/envdash/v1/dashboards/abc123", nil)
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}

			rr := httptest.NewRecorder()

			// Execute middleware
			handler := h.AuthMiddleware(next)
			handler(rr, req)

			// Assert status code
			if rr.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rr.Code, tt.wantStatus)
			}

			// Assert whether next handler was called
			if nextCalled != tt.wantNext {
				t.Fatalf("nextCalled = %v, want %v", nextCalled, tt.wantNext)
			}
		})
	}
}
