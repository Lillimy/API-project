package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
TestMeteoClient_GetWeather verifies:
- correct averaging of temperature and precipitation
- handling of empty data arrays
- error handling on bad API status
*/
func TestMeteoClient_GetWeather(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantTemp   float64
		wantPrecip float64
		expectErr  bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body: `{
				"hourly": {
					"temperature_2m": [10, 14],
					"precipitation": [0, 2]
				}
			}`,
			wantTemp:   12,
			wantPrecip: 1,
		},
		{
			name:       "empty arrays",
			statusCode: http.StatusOK,
			body: `{
				"hourly": {
					"temperature_2m": [],
					"precipitation": []
				}
			}`,
			wantTemp:   0,
			wantPrecip: 0,
		},
		{
			name:       "bad status",
			statusCode: http.StatusInternalServerError,
			body:       `{}`,
			expectErr:  true,
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Mock meteo API server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewMeteoClient(server.URL)
			got, err := client.GetWeather(context.Background(), 62.0, 10.0)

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

			// Validate computed averages
			if got.MeanTemperature != tt.wantTemp {
				t.Fatalf("got temp %v want %v", got.MeanTemperature, tt.wantTemp)
			}
			if got.MeanPrecipitation != tt.wantPrecip {
				t.Fatalf("got precip %v want %v", got.MeanPrecipitation, tt.wantPrecip)
			}
		})
	}
}
