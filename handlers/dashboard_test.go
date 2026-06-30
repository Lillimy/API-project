package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/repository"
	"assignment-2/internal/utility/structs"
)

// Mocks dashboard service responses
type fakeDashboardService struct {
	resp *structs.DashboardResponse
	err  error
}

// Returns configured dashboard response or error
func (f *fakeDashboardService) GetDashboard(ctx context.Context, id string) (*structs.DashboardResponse, error) {
	return f.resp, f.err
}

/*
TestDashboardHandler verifies:
- success response
- invalid method
- missing id
- not found
- internal error
*/
func TestDashboardHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		id         string
		service    *fakeDashboardService
		wantStatus int
	}{
		{
			name:   "success",
			method: http.MethodGet,
			id:     "abc123",
			service: &fakeDashboardService{
				resp: &structs.DashboardResponse{
					Country:       "Norway",
					ISOCode:       "NO",
					Features:      structs.DashboardFeatures{},
					LastRetrieval: "20250415 12:00",
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "method not allowed",
			method:     http.MethodPost,
			id:         "abc123",
			service:    &fakeDashboardService{},
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "missing dashboard id",
			method:     http.MethodGet,
			id:         "",
			service:    &fakeDashboardService{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "registration not found",
			method: http.MethodGet,
			id:     "missing",
			service: &fakeDashboardService{
				err: repository.ErrRegistrationNotFound,
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "internal error",
			method: http.MethodGet,
			id:     "bad",
			service: &fakeDashboardService{
				err: errors.New("boom"),
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &Handler{
				DashboardService: tt.service,
			}

			// Build request path
			path := "/envdash/v1/dashboards"
			if tt.id != "" {
				path += "/" + tt.id
			}

			req := httptest.NewRequest(tt.method, path, nil)
			if tt.id != "" {
				req.SetPathValue("id", tt.id)
			}

			rr := httptest.NewRecorder()
			h.DashboardHandler(rr, req)

			// Check status code
			if rr.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rr.Code, tt.wantStatus)
			}

			// Validate response body on success
			if rr.Code == http.StatusOK {
				var got structs.DashboardResponse
				if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if got.Country != "Norway" {
					t.Fatalf("got country %q, want Norway", got.Country)
				}

				if got.ISOCode != "NO" {
					t.Fatalf("got ISO code %q, want NO", got.ISOCode)
				}

				if got.LastRetrieval == "" {
					t.Fatal("expected lastRetrieval to be set")
				}
			}
		})
	}
}
