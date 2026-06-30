package clients

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
TestCountriesClient_GetByISO verifies:
- successful country lookup
- not found handling
- unexpected API status handling
*/
func TestCountriesClient_GetByISO(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    error
		wantName   string
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body: `[
				{
					"name": {"common": "Norway"},
					"cca2": "NO",
					"capital": ["Oslo"],
					"latlng": [62.0, 10.0],
					"population": 5379475,
					"area": 323802.0,
					"currencies": {"NOK": {}}
				}
			]`,
			wantName: "Norway",
		},
		{
			name:       "not found",
			statusCode: http.StatusNotFound,
			body:       `[]`,
			wantErr:    ErrCountryNotFound,
		},
		{
			name:       "bad status",
			statusCode: http.StatusInternalServerError,
			body:       `{}`,
			wantErr:    errors.New("countries api returned status 500"),
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Mock external API server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewCountriesClient(server.URL)
			got, err := client.GetByISO(context.Background(), "NO")

			// Expecting error case
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Fatalf("got error %v want %v", err, tt.wantErr)
				}
				return
			}

			// Unexpected error
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate response fields
			if got.Name != tt.wantName {
				t.Fatalf("got name %q want %q", got.Name, tt.wantName)
			}
			if got.ISOCode != "NO" {
				t.Fatalf("got iso %q want NO", got.ISOCode)
			}
		})
	}
}

/*
TestCountriesClient_GetByName verifies:
- successful lookup by country name
- correct parsing of currency and fields
*/
func TestCountriesClient_GetByName(t *testing.T) {

	// Mock external API server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[
			{
				"name": {"common": "Sweden"},
				"cca2": "SE",
				"capital": ["Stockholm"],
				"latlng": [62.0, 15.0],
				"population": 10353442,
				"area": 450295.0,
				"currencies": {"SEK": {}}
			}
		]`))
	}))
	defer server.Close()

	client := NewCountriesClient(server.URL)
	got, err := client.GetByName(context.Background(), "Sweden")

	// Check for unexpected error
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Validate parsed response
	if got.Name != "Sweden" {
		t.Fatalf("got %q want Sweden", got.Name)
	}
	if got.BaseCurrency != "SEK" {
		t.Fatalf("got %q want SEK", got.BaseCurrency)
	}
}
