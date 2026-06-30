package structs

/*
Country API structs
*/

// CountryData is the internal representation used by the service layer.
type CountryData struct {
	Name         string
	ISOCode      string
	Capital      string
	Latitude     float64
	Longitude    float64
	Population   int64
	Area         float64
	BaseCurrency string
}

// RestCountriesResponse represents the top-level response from the REST Countries API.
type RestCountriesResponse []RestCountryItem

// RestCountryItem maps the subset of fields used from the REST Countries API.
type RestCountryItem struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Cca2       string              `json:"cca2"`
	Capital    []string            `json:"capital"`
	Latlng     []float64           `json:"latlng"`
	Population int64               `json:"population"`
	Area       float64             `json:"area"`
	Currencies map[string]struct{} `json:"currencies"`
}

/*
OpenAQ API structs
*/
// OpenAQLocationsResponse represents the response when querying nearby monitoring locations.
type OpenAQLocationsResponse struct {
	Results []OpenAQLocation `json:"results"`
}

// OpenAQLocation represents a single monitoring station.
type OpenAQLocation struct {
	ID int `json:"id"`
}

// OpenAQLatestResponse represents the latest measurements for a location.
/*
type OpenAQLatestResponse struct {
	Results []OpenAQLatestMeasurement `json:"results"`
}
*/

type OpenAQLatestResponse struct {
	Results []struct {
		Value     float64 `json:"value"`
		SensorsID int     `json:"sensorsId"`
	} `json:"results"`
}

// OpenAQLatestMeasurement represents a single measurement value.
type OpenAQLatestMeasurement struct {
	Parameter OpenAQParameter `json:"parameter"`
	Value     float64         `json:"value"`
	Unit      string          `json:"unit"`
}

// OpenAQParameter describes the measured pollutant (e.g., PM2.5, PM10).
type OpenAQParameter struct {
	Name string `json:"name"`
}

type OpenAQSensorsResponse struct {
	Results []struct {
		ID        int `json:"id"`
		Parameter struct {
			Name string `json:"name"`
		} `json:"parameter"`
	} `json:"results"`
}
