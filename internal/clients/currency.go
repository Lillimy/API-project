package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CurrencyClient communicates with the currency API.
type CurrencyClient struct {
	BaseURL string
	Client  *http.Client
}

// NewCurrencyClient creates a new currency client with a configured timeout.
func NewCurrencyClient(baseURL string) *CurrencyClient {
	return &CurrencyClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

// CurrencyResponse matches the subset of currency API response fields used by the service.
type CurrencyResponse struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
}

// GetRates retrieves exchange rates from the given base currency to the requested target currencies.
// Returned rates are filtered locally so only requested targets are included.
func (c *CurrencyClient) GetRates(ctx context.Context, base string, targets []string) (map[string]float64, error) {
	if base == "" {
		return nil, fmt.Errorf("missing base currency")
	}

	if len(targets) == 0 {
		return map[string]float64{}, nil
	}

	endpoint := fmt.Sprintf(
		"%s/%s?to=%s",
		c.BaseURL,
		url.PathEscape(base),
		url.QueryEscape(strings.Join(targets, ",")),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Printf("currency client: failed to create request: %v", err)
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		log.Printf("currency client: request failed to %s: %v", endpoint, err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("currency client: unexpected status %d from %s", resp.StatusCode, endpoint)
		return nil, fmt.Errorf("currency api returned status %d", resp.StatusCode)
	}

	var data CurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Printf("currency client: failed to decode response: %v", err)
		return nil, err
	}

	if data.Rates == nil {
		return map[string]float64{}, nil
	}

	return filterRates(data.Rates, targets), nil
}

// filterRates returns only the requested target currencies from a larger rate map.
// Matching is case-insensitive.
func filterRates(allRates map[string]float64, targets []string) map[string]float64 {
	if len(targets) == 0 || len(allRates) == 0 {
		return map[string]float64{}
	}

	targetSet := make(map[string]struct{}, len(targets))
	for _, t := range targets {
		targetSet[strings.ToUpper(t)] = struct{}{}
	}

	filtered := make(map[string]float64)
	for code, value := range allRates {
		if _, ok := targetSet[strings.ToUpper(code)]; ok {
			filtered[code] = value
		}
	}

	return filtered
}
