package structs

// DashboardResponse is the top-level response returned by the dashboard endpoint.
type DashboardResponse struct {
	Country       string            `json:"country"`       // Country name (e.g., "Norway")
	ISOCode       string            `json:"isoCode"`       // ISO country code (e.g., "NO")
	Features      DashboardFeatures `json:"features"`      // Selected feature data
	LastRetrieval string            `json:"lastRetrieval"` // LastRetrieval is an ISO 8601 timestamp (RFC3339)
}

// DashboardFeatures contains optional fields based on requested features.
// Pointer fields + omitempty ensure that only requested/available data is returned.
type DashboardFeatures struct {
	Temperature      *float64           `json:"temperature,omitempty"`      // Mean temperature
	Precipitation    *float64           `json:"precipitation,omitempty"`    // Mean precipitation
	AirQuality       *AirQuality        `json:"airQuality,omitempty"`       // PM2.5 / PM10 data
	Capital          *string            `json:"capital,omitempty"`          // Capital city
	Coordinates      *Coordinates       `json:"coordinates,omitempty"`      // Latitude/Longitude
	Population       *int64             `json:"population,omitempty"`       // Population count
	Area             *float64           `json:"area,omitempty"`             // Country area
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"` // Exchange rates
}

// Coordinates represents geographic coordinates of a country.
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// AirQuality represents aggregated PM values and a derived air-quality level.
type AirQuality struct {
	PM25  float64 `json:"pm25"`  // PM2.5 concentration
	PM10  float64 `json:"pm10"`  // PM10 concentration
	Level string  `json:"level"` // AQI-style category (e.g., "Good", "Moderate")
}
