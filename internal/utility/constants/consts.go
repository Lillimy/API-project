package constants

import "time"

const (
	// External API base urls
	CountriesAPI = "http://129.241.150.113:8080/v3.1/"     // Used for country metadata
	OpenmeteoAPI = "https://api.open-meteo.com/v1/"        // Used for weather data
	OpenaqAPI    = "https://api.openaq.org/v3/"            // Used for air quality data, requires API key
	NominatimAPI = "https://nominatim.openstreetmap.org/"  // Used for geocoding / reverse geocoding
	CurrencyAPI  = "http://129.241.150.113:9090/currency/" // Used for exchange rates
	Version      = "v1"                                    // Version of the API returned in /status

	// Lifecycle event types
	EventRegister  = "REGISTER"
	EventChange    = "CHANGE"
	EventDelete    = "DELETE"
	EventInvoke    = "INVOKE"
	EventThreshold = "THRESHOLD"

	// Firestore collection names
	NotificationCollection = "notifications"
	AuthCollection         = "api_keys"
	CollectionName         = "registration"
	CacheCollection        = "cache"

	// Cache TTL (time-to-live)
	WeatherTTL  = 15 * time.Minute
	AirTTL      = 15 * time.Minute
	CountryTTL  = 24 * time.Hour
	CurrencyTTL = 6 * time.Hour
)
