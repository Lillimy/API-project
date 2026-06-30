package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
TestOpenAQClient_GetAirQuality verifies:
- successful aggregation of PM2.5 and PM10 values across locations
- fallback behavior when no nearby stations are found
- fallback behavior when measurements are unavailable
*/
func TestOpenAQClient_GetAirQuality(t *testing.T) {
	tests := []struct {
		name      string
		locations string
		sensors   map[string]string
		latest    map[string]string
		wantPM25  float64
		wantPM10  float64
		wantLevel string
	}{
		{
			name: "success",
			locations: `{
				"results": [
					{"id": 1},
					{"id": 2}
				]
			}`,
			sensors: map[string]string{
				"/locations/1/sensors": `{
					"results": [
						{"id": 101, "parameter": {"name": "pm25"}},
						{"id": 102, "parameter": {"name": "pm10"}}
					]
				}`,
				"/locations/2/sensors": `{
					"results": [
						{"id": 201, "parameter": {"name": "pm25"}},
						{"id": 202, "parameter": {"name": "pm10"}}
					]
				}`,
			},
			latest: map[string]string{
				"/locations/1/latest": `{
					"results": [
						{"sensorsId": 101, "value": 10},
						{"sensorsId": 102, "value": 20}
					]
				}`,
				"/locations/2/latest": `{
					"results": [
						{"sensorsId": 201, "value": 14},
						{"sensorsId": 202, "value": 30}
					]
				}`,
			},
			wantPM25:  12,
			wantPM10:  25,
			wantLevel: "Good",
		},
		{
			name: "no nearby stations",
			locations: `{
				"results": []
			}`,
			sensors:   map[string]string{},
			latest:    map[string]string{},
			wantPM25:  -1,
			wantPM10:  -1,
			wantLevel: "unknown",
		},
		{
			name: "stations but no usable measurements",
			locations: `{
				"results": [
					{"id": 1}
				]
			}`,
			sensors: map[string]string{
				"/locations/1/sensors": `{
					"results": [
						{"id": 101, "parameter": {"name": "temperature"}}
					]
				}`,
			},
			latest: map[string]string{
				"/locations/1/latest": `{
					"results": [
						{"sensorsId": 101, "value": 18}
					]
				}`,
			},
			wantPM25:  -1,
			wantPM10:  -1,
			wantLevel: "unknown",
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Mock OpenAQ API server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch r.URL.Path {
				case "/locations":
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(tt.locations))

				case "/locations/1/sensors", "/locations/2/sensors":
					body, ok := tt.sensors[r.URL.Path]
					if !ok {
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{}`))
						return
					}
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(body))

				case "/locations/1/latest", "/locations/2/latest":
					body, ok := tt.latest[r.URL.Path]
					if !ok {
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{}`))
						return
					}
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(body))

				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{}`))
				}
			}))
			defer server.Close()

			client := NewOpenAQClient(server.URL)
			client.APIKey = "" // no auth required for test

			got, err := client.GetAirQuality(context.Background(), 62.0, 10.0)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate aggregated response
			if got.PM25 != tt.wantPM25 {
				t.Fatalf("got PM25 %v want %v", got.PM25, tt.wantPM25)
			}
			if got.PM10 != tt.wantPM10 {
				t.Fatalf("got PM10 %v want %v", got.PM10, tt.wantPM10)
			}
			if got.Level != tt.wantLevel {
				t.Fatalf("got level %q want %q", got.Level, tt.wantLevel)
			}
		})
	}
}

/*
TestOpenAQClient_GetJSON verifies:
- successful JSON decoding
- unauthorized responses return an error
- unexpected status codes return an error
*/
func TestOpenAQClient_GetJSON(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		body      string
		expectErr bool
	}{
		{
			name:      "success",
			status:    http.StatusOK,
			body:      `{"results":[]}`,
			expectErr: false,
		},
		{
			name:      "unauthorized",
			status:    http.StatusUnauthorized,
			body:      `{}`,
			expectErr: true,
		},
		{
			name:      "bad status",
			status:    http.StatusInternalServerError,
			body:      `{}`,
			expectErr: true,
		},
	}

	// Run table-driven tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Mock API server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewOpenAQClient(server.URL)
			client.APIKey = "test-key"

			var dst map[string]interface{}
			err := client.getJSON(context.Background(), server.URL+"/test", &dst)

			// Validate expected error behavior
			if tt.expectErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

/*
TestAverageOrMinusOne verifies:
- average is returned for non-empty slices
- -1 is returned for empty slices
*/
func TestAverageOrMinusOne(t *testing.T) {
	if got := averageOrMinusOne([]float64{10, 20, 30}); got != 20 {
		t.Fatalf("got %v want 20", got)
	}

	if got := averageOrMinusOne(nil); got != -1 {
		t.Fatalf("got %v want -1", got)
	}
}

/*
TestLevelFromPM verifies:
- the worse AQI category is returned between PM2.5 and PM10
*/
func TestLevelFromPM(t *testing.T) {
	got := levelFromPM(10, 200)
	if got != "Unhealthy for Sensitive Groups" {
		t.Fatalf("got %q want %q", got, "Unhealthy for Sensitive Groups")
	}
}
