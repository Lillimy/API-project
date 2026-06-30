package structs

// StatusResponse is the top-level response returned by the dashboard endpoint.
type StatusResponse struct {
	RestCountriesAPI int    `json:"countries_api"`
	OpenMeteo        int    `json:"meteo_api"`
	OpenAQ           int    `json:"openaq_api"`
	Nominatim        int    `json:"nominatim_api"`
	CurrenciesAPI    int    `json:"currency_api"`
	NotificationsDB  int    `json:"notification_db"`
	Webhooks         int    `json:"webhooks"`
	Version          string `json:"version"`
	Uptime           int    `json:"uptime"`
}
