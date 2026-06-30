package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// MeteoClient communicates with the Open-Meteo API.
type MeteoClient struct {
	BaseURL string
	Client  *http.Client
}

// NewMeteoClient creates a new weather client with a configured timeout.
func NewMeteoClient(baseURL string) *MeteoClient {
	return &MeteoClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// MeteoResponse matches the subset of Open-Meteo response fields used by the service.
type MeteoResponse struct {
	Hourly struct {
		Temperature []float64 `json:"temperature_2m"`
		Precip      []float64 `json:"precipitation"`
	} `json:"hourly"`
}

// WeatherData contains aggregated weather values used by the dashboard.
type WeatherData struct {
	MeanTemperature   float64
	MeanPrecipitation float64
}

// GetWeather fetches forecast data for the given coordinates and returns
// mean temperature and mean precipitation across all returned hourly values.
func (c *MeteoClient) GetWeather(ctx context.Context, lat, lon float64) (*WeatherData, error) {
	endpoint := fmt.Sprintf(
		"%s/forecast?latitude=%f&longitude=%f&hourly=temperature_2m,precipitation",
		c.BaseURL, lat, lon,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Printf("meteo client: failed to create request: %v", err)
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		log.Printf("meteo client: request failed to %s: %v", endpoint, err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("meteo client: unexpected status %d from %s", resp.StatusCode, endpoint)
		return nil, fmt.Errorf("meteo api returned %d", resp.StatusCode)
	}

	var data MeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Printf("meteo client: failed to decode response: %v", err)
		return nil, err
	}

	return &WeatherData{
		MeanTemperature:   mean(data.Hourly.Temperature),
		MeanPrecipitation: mean(data.Hourly.Precip),
	}, nil
}

// mean returns the arithmetic mean of a slice of float values.
// If the slice is empty, 0 is returned.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
