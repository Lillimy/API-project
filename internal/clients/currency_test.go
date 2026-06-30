package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
TestCurrencyClient_GetRates verifies:
- successful rate retrieval with filtering
- validation of missing base currency
- handling of empty targets
- error handling on bad API status
*/
func TestCurrencyClient_GetRates(t *testing.T) {
	tests := []struct {
		name       string
		base       string
		targets    []string
		statusCode int
		body       string
		wantLen    int
		expectErr  bool
	}{
		{
			name:       "success with filtering",
			base:       "SEK",
			targets:    []string{"EUR", "USD"},
			statusCode: http.StatusOK,
			body: `{
				"base": "SEK",
				"rates": {
					"EUR": 0.09,
					"USD": 0.10,
					"NOK": 1.02
				}
			}`,
			wantLen: 2,
		},
		{
			name:      "missing base",
			base:      "",
			targets:   []string{"EUR"},
			expectErr: true,
		},
		{
			name:       "empty targets",
			base:       "SEK",
			targets:    []string{},
			statusCode: http.StatusOK,
			body:       `{}`,
			wantLen:    0,
		},
		{
			name:       "bad status",
			base:       "SEK",
			targets:    []string{"EUR"},
			statusCode: http.StatusInternalServerError,
			body:       `{}`,
			expectErr:  true,
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Mock currency API server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewCurrencyClient(server.URL)
			got, err := client.GetRates(context.Background(), tt.base, tt.targets)

			// Expect error case
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			// Unexpected error
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate number of returned rates
			if len(got) != tt.wantLen {
				t.Fatalf("got %d rates want %d", len(got), tt.wantLen)
			}
		})
	}
}
