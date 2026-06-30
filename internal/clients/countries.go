package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"assignment-2/internal/utility/structs"
)

// ErrCountryNotFound is returned when no country matches the query.
var ErrCountryNotFound = errors.New("country not found")

// CountriesClient communicates with the REST Countries API.
type CountriesClient struct {
	BaseURL string
	Client  *http.Client
}

// NewCountriesClient creates a new client with a configured timeout.
func NewCountriesClient(baseURL string) *CountriesClient {
	return &CountriesClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

// GetByISO retrieves country data using an ISO code (e.g., "NO").
func (c *CountriesClient) GetByISO(ctx context.Context, iso string) (*structs.CountryData, error) {
	endpoint := fmt.Sprintf("%s/alpha/%s", c.BaseURL, url.PathEscape(iso))
	return c.fetchCountry(ctx, endpoint)
}

// GetByName retrieves country data using a country name (e.g., "Norway").
func (c *CountriesClient) GetByName(ctx context.Context, name string) (*structs.CountryData, error) {
	endpoint := fmt.Sprintf("%s/name/%s", c.BaseURL, url.PathEscape(name))
	return c.fetchCountry(ctx, endpoint)
}

// fetchCountry performs the HTTP request and maps the API response to internal struct.
func (c *CountriesClient) fetchCountry(ctx context.Context, endpoint string) (*structs.CountryData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Printf("countries client: failed to create request: %v", err)
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		log.Printf("countries client: request failed to %s: %v", endpoint, err)
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// expected
	case http.StatusNotFound:
		// normal case → do NOT log
		return nil, ErrCountryNotFound
	default:
		log.Printf("countries client: unexpected status %d from %s", resp.StatusCode, endpoint)
		return nil, fmt.Errorf("countries api returned status %d", resp.StatusCode)
	}

	var raw structs.RestCountriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		log.Printf("countries client: failed to decode response: %v", err)
		return nil, err
	}

	if len(raw) == 0 {
		// treat as not found, no need to log
		return nil, ErrCountryNotFound
	}

	return mapCountryData(raw[0]), nil
}

// mapCountryData converts API response into internal CountryData struct.
func mapCountryData(item structs.RestCountryItem) *structs.CountryData {
	data := &structs.CountryData{
		Name:       item.Name.Common,
		ISOCode:    item.Cca2,
		Population: item.Population,
		Area:       item.Area,
	}

	// Extract capital if available.
	if len(item.Capital) > 0 {
		data.Capital = item.Capital[0]
	}

	// Extract coordinates if available.
	if len(item.Latlng) >= 2 {
		data.Latitude = item.Latlng[0]
		data.Longitude = item.Latlng[1]
	}

	// Extract first currency code (if present).
	for code := range item.Currencies {
		data.BaseCurrency = code
		break
	}

	return data
}
