package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"assignment-2/internal/utility/structs"
)

// ErrNoNearbyStations is returned when no monitoring locations are found
// within the configured search radius.
var ErrNoNearbyStations = errors.New("no nearby stations")

// OpenAQClient communicates with the OpenAQ v3 API.
type OpenAQClient struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

// NewOpenAQClient creates a new OpenAQ client.
// The API key is read from the OPENAQ_API_KEY environment variable.
func NewOpenAQClient(baseURL string) *OpenAQClient {
	return &OpenAQClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  os.Getenv("OPENAQ_API_KEY"),
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// AirQualityData contains aggregated PM2.5 / PM10 values and the derived AQI level.
type AirQualityData struct {
	PM25  float64
	PM10  float64
	Level string
}

// GetAirQuality finds nearby monitoring locations, fetches their latest measurements,
// aggregates PM2.5 and PM10 values, and derives an air-quality level.
// If no data is available, fallback values are returned.
func (c *OpenAQClient) GetAirQuality(ctx context.Context, lat, lon float64) (*AirQualityData, error) {
	locationIDs, err := c.getNearbyLocationIDs(ctx, lat, lon)
	log.Printf("openaq nearby ids: ids=%v err=%v", locationIDs, err)
	if err != nil {
		return nil, err
	}

	if len(locationIDs) == 0 {
		return &AirQualityData{
			PM25:  -1,
			PM10:  -1,
			Level: "unknown",
		}, nil
	}

	var pm25Values []float64
	var pm10Values []float64

	for _, id := range locationIDs {
		sensorParams, err := c.getSensorsForLocation(ctx, id)
		if err != nil {
			log.Printf("openaq client: failed to fetch sensors for location %d: %v", id, err)
			continue
		}

		latest, err := c.getLatestForLocation(ctx, id)
		if err != nil {
			log.Printf("openaq client: failed to fetch latest measurements for location %d: %v", id, err)
			continue
		}

		for _, m := range latest.Results {
			paramName, ok := sensorParams[m.SensorsID]
			if !ok {
				continue
			}

			switch paramName {
			case "pm25", "pm2.5":
				pm25Values = append(pm25Values, m.Value)
			case "pm10":
				pm10Values = append(pm10Values, m.Value)
			}
		}
	}

	log.Printf("openaq pm25 values=%v pm10 values=%v", pm25Values, pm10Values)

	if len(pm25Values) == 0 && len(pm10Values) == 0 {
		return &AirQualityData{
			PM25:  -1,
			PM10:  -1,
			Level: "unknown",
		}, nil
	}

	pm25 := averageOrMinusOne(pm25Values)
	pm10 := averageOrMinusOne(pm10Values)

	return &AirQualityData{
		PM25:  pm25,
		PM10:  pm10,
		Level: levelFromPM(pm25, pm10),
	}, nil
}

// getNearbyLocationIDs retrieves location IDs within 50 km of the given coordinates.
func (c *OpenAQClient) getNearbyLocationIDs(ctx context.Context, lat, lon float64) ([]int, error) {
	q := url.Values{}
	q.Set("coordinates", fmt.Sprintf("%.4f,%.4f", lat, lon))
	q.Set("radius", "25000")
	q.Set("limit", "10")

	endpoint := fmt.Sprintf("%s/locations?%s", c.BaseURL, q.Encode())

	var out structs.OpenAQLocationsResponse
	if err := c.getJSON(ctx, endpoint, &out); err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(out.Results))
	for _, loc := range out.Results {
		ids = append(ids, loc.ID)
	}

	return ids, nil
}

// getLatestForLocation retrieves the latest measurements for a specific location.
func (c *OpenAQClient) getLatestForLocation(ctx context.Context, locationID int) (*structs.OpenAQLatestResponse, error) {
	endpoint := fmt.Sprintf("%s/locations/%s/latest", c.BaseURL, strconv.Itoa(locationID))

	var out structs.OpenAQLatestResponse
	if err := c.getJSON(ctx, endpoint, &out); err != nil {
		return nil, err
	}

	return &out, nil
}

// getJSON performs an authenticated GET request against the OpenAQ API
// and decodes the JSON response into dst.
func (c *OpenAQClient) getJSON(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Printf("openaq client: failed to create request: %v", err)
		return err
	}

	req.Header.Set("Accept", "application/json")

	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		log.Printf("openaq client: request failed to %s: %v", endpoint, err)
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// Expected
	case http.StatusUnauthorized:
		log.Printf("openaq client: unauthorized request to %s", endpoint)
		return fmt.Errorf("openaq unauthorized: invalid or missing API key")
	case http.StatusUnprocessableEntity:
		log.Printf("openaq client: invalid query (422) for %s", endpoint)
		return fmt.Errorf("openaq api returned status 422")
	default:
		log.Printf("openaq client: unexpected status %d from %s", resp.StatusCode, endpoint)
		return fmt.Errorf("openaq api returned status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		log.Printf("openaq client: failed to decode response: %v", err)
		return err
	}

	return nil
}

// averageOrMinusOne returns the arithmetic mean of values,
// or -1 if the slice is empty.
func averageOrMinusOne(values []float64) float64 {
	if len(values) == 0 {
		return -1
	}

	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// levelFromPM returns the worse category between PM2.5 and PM10.
func levelFromPM(pm25, pm10 float64) string {
	pm25Level := pm25Category(pm25)
	pm10Level := pm10Category(pm10)

	if levelRank(pm10Level) > levelRank(pm25Level) {
		return pm10Level
	}
	return pm25Level
}

// pm25Category maps PM2.5 concentration to an AQI-style category.
func pm25Category(v float64) string {
	switch {
	case v < 0:
		return "unknown"
	case v <= 12.0:
		return "Good"
	case v <= 35.4:
		return "Moderate"
	case v <= 55.4:
		return "Unhealthy for Sensitive Groups"
	case v <= 150.4:
		return "Unhealthy"
	case v <= 250.4:
		return "Very Unhealthy"
	default:
		return "Hazardous"
	}
}

// pm10Category maps PM10 concentration to an AQI-style category.
func pm10Category(v float64) string {
	switch {
	case v < 0:
		return "unknown"
	case v <= 54:
		return "Good"
	case v <= 154:
		return "Moderate"
	case v <= 254:
		return "Unhealthy for Sensitive Groups"
	case v <= 354:
		return "Unhealthy"
	case v <= 424:
		return "Very Unhealthy"
	default:
		return "Hazardous"
	}
}

// levelRank gives each AQI category a severity rank.
func levelRank(level string) int {
	switch level {
	case "Good":
		return 1
	case "Moderate":
		return 2
	case "Unhealthy for Sensitive Groups":
		return 3
	case "Unhealthy":
		return 4
	case "Very Unhealthy":
		return 5
	case "Hazardous":
		return 6
	default:
		return 0
	}
}

/*
Gets the sensors for a location to accuratly provide data
*/
func (c *OpenAQClient) getSensorsForLocation(ctx context.Context, locationID int) (map[int]string, error) {
	endpoint := fmt.Sprintf("%s/locations/%d/sensors", c.BaseURL, locationID)

	var out structs.OpenAQSensorsResponse
	if err := c.getJSON(ctx, endpoint, &out); err != nil {
		return nil, err
	}

	sensorParams := make(map[int]string)
	for _, s := range out.Results {
		sensorParams[s.ID] = strings.ToLower(s.Parameter.Name)
	}

	return sensorParams, nil
}
