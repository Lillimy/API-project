package structs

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

type RestCountriesResponse []struct {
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
