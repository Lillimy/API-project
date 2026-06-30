package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"assignment-2/internal/repository"
)

/*
fakeAuthService is a mock implementation of the AuthService interface.

It allows tests to control the behavior of:
- Register (API key creation)
- Validate (not used in these tests)
- Delete (API key deletion)

By setting the struct fields, we can simulate success and error scenarios.
*/
type fakeAuthService struct {
	registerResp *repository.APIKey
	registerErr  error
	validateErr  error
	deleteErr    error
}

/*
Register simulates API key creation.

Returns:
- registerResp if successful
- registerErr if an error is configured
*/
func (f *fakeAuthService) Register(ctx context.Context, name, email string) (*repository.APIKey, error) {
	return f.registerResp, f.registerErr
}

/*
Validate simulates API key validation.

Not used in these tests but included to satisfy the interface.
*/
func (f *fakeAuthService) Validate(ctx context.Context, key string) error {
	return f.validateErr
}

/*
Delete simulates API key deletion.

Returns:
- nil on success
- deleteErr if deletion should fail
*/
func (f *fakeAuthService) Delete(ctx context.Context, key string) error {
	return f.deleteErr
}

/*
TestAuthenticationHandler_Post tests the POST /auth endpoint.

It verifies:
- Successful API key creation
- Handling of invalid JSON
- Validation of required fields
- Service-level errors
- Rejection of unsupported HTTP methods

Each test case configures:
- HTTP method
- Request body
- Fake service behavior
- Expected HTTP status code
*/
func TestAuthenticationHandler_Post(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		service    *fakeAuthService
		wantStatus int
	}{
		{
			name:   "success",
			method: http.MethodPost,
			body:   `{"name":"client-a","email":"a@example.com"}`,
			service: &fakeAuthService{
				registerResp: &repository.APIKey{
					Key:       "sk-envdash-123",
					Name:      "client-a",
					Email:     "a@example.com",
					CreatedAt: time.Now(),
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad json",
			method:     http.MethodPost,
			body:       `{bad json}`,
			service:    &fakeAuthService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing fields",
			method:     http.MethodPost,
			body:       `{"name":"","email":""}`,
			service:    &fakeAuthService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "service error",
			method: http.MethodPost,
			body:   `{"name":"client-a","email":"a@example.com"}`,
			service: &fakeAuthService{
				registerErr: context.DeadlineExceeded,
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "method not allowed",
			method:     http.MethodGet,
			body:       ``,
			service:    &fakeAuthService{},
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	/*
		Run each test case as a subtest using t.Run.

		For each case:
		- Create a handler with the fake service
		- Build an HTTP request using httptest
		- Record the response
		- Assert that the status code matches expectation
	*/
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &Handler{AuthService: tt.service}

			req := httptest.NewRequest(tt.method, "/envdash/v1/auth", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			h.AuthenticationHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rr.Code, tt.wantStatus)
			}
		})
	}
}

/*
TestAuthenticationHandler_Delete tests the DELETE /auth/{key} endpoint.

It verifies:
- Successful deletion of an API key
- Handling of missing key in request path
- Proper response when the key does not exist

Each test case defines:
- The HTTP method
- The API key (path parameter)
- Fake service behavior
- Expected HTTP status code
*/
func TestAuthenticationHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		key        string
		service    *fakeAuthService
		wantStatus int
	}{
		{
			name:       "success",
			method:     http.MethodDelete,
			key:        "sk-envdash-123",
			service:    &fakeAuthService{},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "missing key",
			method:     http.MethodDelete,
			key:        "",
			service:    &fakeAuthService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "delete fails",
			method: http.MethodDelete,
			key:    "missing",
			service: &fakeAuthService{
				deleteErr: repository.ErrAPIKeyNotFound,
			},
			wantStatus: http.StatusNotFound,
		},
	}

	/*
		Run each delete test case as a subtest.

		Key details:
		- Path is dynamically built depending on whether a key exists
		- req.SetPathValue is used to simulate path parameters
		- Response is validated via status code
	*/
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &Handler{AuthService: tt.service}

			path := "/envdash/v1/auth"
			if tt.key != "" {
				path += "/" + tt.key
			}

			req := httptest.NewRequest(tt.method, path, nil)
			if tt.key != "" {
				req.SetPathValue("key", tt.key)
			}

			rr := httptest.NewRecorder()
			h.AuthenticationHandler(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rr.Code, tt.wantStatus)
			}
		})
	}
}
