package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloud.google.com/go/firestore"
)

/*
TestStatusHandler verifies overall system health endpoint behavior.

It checks:
- All dependencies healthy → 200
- Any dependency unhealthy → 500
- Invalid HTTP method → 405
*/
func TestStatusHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		upstreamCode   int
		meteoCode      int
		openAQCode     int
		currencyCode   int
		notificationDB int
		webhooks       int
		wantStatus     int
	}{
		{
			name:           "all healthy",
			method:         http.MethodGet,
			upstreamCode:   http.StatusOK,
			meteoCode:      http.StatusOK,
			openAQCode:     http.StatusOK,
			currencyCode:   http.StatusOK,
			notificationDB: http.StatusOK,
			webhooks:       4,
			wantStatus:     http.StatusOK,
		},
		{
			name:           "upstream unhealthy",
			method:         http.MethodGet,
			upstreamCode:   http.StatusServiceUnavailable,
			meteoCode:      http.StatusOK,
			openAQCode:     http.StatusOK,
			currencyCode:   http.StatusOK,
			notificationDB: http.StatusOK,
			webhooks:       4,
			wantStatus:     http.StatusInternalServerError,
		},
		{
			name:           "meteo unhealthy",
			method:         http.MethodGet,
			upstreamCode:   http.StatusOK,
			meteoCode:      http.StatusServiceUnavailable,
			openAQCode:     http.StatusOK,
			currencyCode:   http.StatusOK,
			notificationDB: http.StatusOK,
			webhooks:       4,
			wantStatus:     http.StatusInternalServerError,
		},
		{
			name:           "notification db unhealthy",
			method:         http.MethodGet,
			upstreamCode:   http.StatusOK,
			meteoCode:      http.StatusOK,
			openAQCode:     http.StatusOK,
			currencyCode:   http.StatusOK,
			notificationDB: http.StatusServiceUnavailable,
			webhooks:       0,
			wantStatus:     http.StatusInternalServerError,
		},
		{
			name:           "method not allowed",
			method:         http.MethodPost,
			upstreamCode:   http.StatusOK,
			meteoCode:      http.StatusOK,
			openAQCode:     http.StatusOK,
			currencyCode:   http.StatusOK,
			notificationDB: http.StatusOK,
			webhooks:       4,
			wantStatus:     http.StatusMethodNotAllowed,
		},
	}

	// Run table-driven test cases
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldUpstreamChecker := upstreamChecker
			oldNotificationDBChecker := notificationDBChecker
			oldMeteoChecker := meteoChecker
			oldOpenAQChecker := openAQChecker
			oldCurrencyChecker := currencyChecker

			// Restore original functions after test completes
			defer func() {
				upstreamChecker = oldUpstreamChecker
				notificationDBChecker = oldNotificationDBChecker
				meteoChecker = oldMeteoChecker
				openAQChecker = oldOpenAQChecker
				currencyChecker = oldCurrencyChecker
			}()

			// Mock dependency health checks
			upstreamChecker = func(client *http.Client, url string) int {
				return tt.upstreamCode
			}

			meteoChecker = func(client *http.Client) int {
				return tt.meteoCode
			}

			openAQChecker = func(client *http.Client) int {
				return tt.openAQCode
			}

			currencyChecker = func(client *http.Client) int {
				return tt.currencyCode
			}

			notificationDBChecker = func(ctx context.Context, client *firestore.Client) (int, int) {
				return tt.notificationDB, tt.webhooks
			}

			h := &Handler{}

			req := httptest.NewRequest(tt.method, "/envdash/v1/status", nil)
			rr := httptest.NewRecorder()

			// Execute handler
			h.StatusHandler(rr, req)

			// Assert response status
			if rr.Code != tt.wantStatus {
				t.Fatalf("got status %d want %d", rr.Code, tt.wantStatus)
			}
		})
	}
}
