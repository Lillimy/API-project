package services

import (
	"assignment-2/internal/clients"
	"assignment-2/internal/repository"
	"assignment-2/internal/utility/calcutil"
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
)

// CountryResolver provides country metadata from the countries API.
type CountryResolver interface {
	GetByISO(ctx context.Context, iso string) (*structs.CountryData, error)
	GetByName(ctx context.Context, name string) (*structs.CountryData, error)
}

// WeatherResolver provides weather data from Open-Meteo.
type WeatherResolver interface {
	GetWeather(ctx context.Context, lat, lon float64) (*clients.WeatherData, error)
}

// CurrencyResolver provides exchange rates for selected target currencies.
type CurrencyResolver interface {
	GetRates(ctx context.Context, base string, targets []string) (map[string]float64, error)
}

// AirQualityResolver provides PM2.5 / PM10 air quality data.
type AirQualityResolver interface {
	GetAirQuality(ctx context.Context, lat, lon float64) (*clients.AirQualityData, error)
}

// DashboardService builds a populated dashboard from stored registration data and live upstream API data.
type DashboardService struct {
	Registrations RegistrationRepository
	Countries     CountryResolver
	Meteo         WeatherResolver
	Currency      CurrencyResolver
	AirQuality    AirQualityResolver
	Cache         *CacheService
	Client        *firestore.Client
}

// NewDashboardService constructs a dashboard service with all required dependencies.
func NewDashboardService(
	regRepo RegistrationRepository,
	countries CountryResolver,
	meteo WeatherResolver,
	currency CurrencyResolver,
	airQuality AirQualityResolver,
	cache *CacheService,
	client *firestore.Client,
) *DashboardService {
	return &DashboardService{
		Registrations: regRepo,
		Countries:     countries,
		Meteo:         meteo,
		Currency:      currency,
		AirQuality:    airQuality,
		Cache:         cache,
		Client:        client,
	}
}

/*
GetDashboard retrieves a stored registration and builds a populated dashboard.
The method degrades gracefully if non-critical upstreams fail: fields that cannot be populated are omitted
or replaced with fallback values.
*/
func (s *DashboardService) GetDashboard(ctx context.Context, id string) (*structs.DashboardResponse, error) {
	reg, err := s.Registrations.GetRegistration(ctx, id)
	if err != nil {
		return nil, err
	}
	if reg == nil {
		return nil, repository.ErrRegistrationNotFound
	}

	countryData, err := s.resolveCountry(ctx, reg)
	if err != nil {
		return nil, err
	}

	resp := &structs.DashboardResponse{
		Country:       countryData.Name,
		ISOCode:       countryData.ISOCode,
		Features:      structs.DashboardFeatures{},
		LastRetrieval: calcutil.NowFormatted(),
	}

	// Apply requested feature groups one by one.
	// Each helper is responsible for graceful degradation in its own area.
	s.applyCountryFeatures(resp, reg, countryData)
	s.applyWeatherFeatures(ctx, resp, reg, countryData)
	s.applyCurrencyFeatures(ctx, resp, reg, countryData)
	s.applyAirQualityFeatures(ctx, resp, reg, countryData)

	// Trigger the INVOKE lifecycle event after a successful dashboard retrieval.
	// Webhook failure should not prevent the dashboard response from being returned.
	if s.Client != nil {
		if err := TriggerLifecycleEvent(ctx, s.Client, constants.EventInvoke, resp.ISOCode); err != nil {
			log.Printf("failed to trigger INVOKE webhook for isoCode=%s: %v", resp.ISOCode, err)
		}

		if resp.Features.Temperature != nil {
			_ = TriggerThresholdEvent(ctx, s.Client, resp.ISOCode, "temperature", *resp.Features.Temperature)
		}
		if resp.Features.Precipitation != nil {
			_ = TriggerThresholdEvent(ctx, s.Client, resp.ISOCode, "precipitation", *resp.Features.Precipitation)
		}
		if resp.Features.AirQuality != nil {
			_ = TriggerThresholdEvent(ctx, s.Client, resp.ISOCode, "pm25", resp.Features.AirQuality.PM25)
			_ = TriggerThresholdEvent(ctx, s.Client, resp.ISOCode, "pm10", resp.Features.AirQuality.PM10)
		}
	}

	return resp, nil
}

/*
resolveCountry resolves the country metadata needed by the dashboard.
A registration may specify either an ISO code or a country name.
*/
func (s *DashboardService) resolveCountry(ctx context.Context, reg *structs.Registration) (*structs.CountryData, error) {
	if reg.IsoCode != "" {
		if s.Cache != nil {
			data, err := s.Cache.FetchCountry(ctx, s, reg.IsoCode, constants.CountryTTL)
			if err != nil {
				return nil, err
			}
			return &structs.CountryData{
				Name:         data["name"].(string),
				Capital:      data["capital"].(string),
				Population:   data["population"].(int64),
				Area:         data["area"].(float64),
				Latitude:     data["latitude"].(float64),
				Longitude:    data["longitude"].(float64),
				BaseCurrency: data["currency"].(string),
				ISOCode:      reg.IsoCode,
			}, nil
		}

		return s.Countries.GetByISO(ctx, reg.IsoCode)
	}

	if reg.Country != "" {
		return s.Countries.GetByName(ctx, reg.Country)
	}

	return nil, fmt.Errorf("registration missing country and isoCode")
}

/*
applyCountryFeatures populates dashboard fields derived from country metadata.
*/
func (s *DashboardService) applyCountryFeatures(
	resp *structs.DashboardResponse,
	reg *structs.Registration,
	countryData *structs.CountryData,
) {
	if reg.Features.Capital {
		resp.Features.Capital = &countryData.Capital
	}

	if reg.Features.Coordinates {
		resp.Features.Coordinates = &structs.Coordinates{
			Latitude:  countryData.Latitude,
			Longitude: countryData.Longitude,
		}
	}

	if reg.Features.Population {
		resp.Features.Population = &countryData.Population
	}

	if reg.Features.Area {
		resp.Features.Area = &countryData.Area
	}
}

/*
applyWeatherFeatures populates weather-related dashboard fields.
If the weather API fails, the dashboard is still returned without these fields.
*/
func (s *DashboardService) applyWeatherFeatures(
	ctx context.Context,
	resp *structs.DashboardResponse,
	reg *structs.Registration,
	countryData *structs.CountryData,
) {
	if !reg.Features.Temperature && !reg.Features.Precipitation {
		return
	}

	//weather, err := s.Meteo.GetWeather(ctx, countryData.Latitude, countryData.Longitude)
	data, err := s.Cache.FetchWeather(ctx, s, countryData.Latitude,
		countryData.Longitude, constants.WeatherTTL)

	if err != nil || data == nil {
		return
	}

	if reg.Features.Temperature {
		val := calcutil.RoundTo(data["meanTemperature"].(float64), 1)
		resp.Features.Temperature = &val
	}

	if reg.Features.Precipitation {
		val := calcutil.RoundTo(data["meanPrecipitation"].(float64), 2)
		resp.Features.Precipitation = &val
	}
}

/*
applyCurrencyFeatures populates exchange rates for the requested target currencies.
If exchange rates cannot be retrieved, the dashboard still succeeds without them.
*/
func (s *DashboardService) applyCurrencyFeatures(
	ctx context.Context,
	resp *structs.DashboardResponse,
	reg *structs.Registration,
	countryData *structs.CountryData,
) {
	if len(reg.Features.TargetCurrencies) == 0 {
		return
	}

	if countryData.BaseCurrency == "" {
		return
	}

	//rates, err := s.Currency.GetRates(ctx, countryData.BaseCurrency, reg.Features.TargetCurrencies)
	data, err := s.Cache.FetchCurrency(
		ctx,
		s,
		countryData.BaseCurrency,
		reg.Features.TargetCurrencies,
		constants.CurrencyTTL,
	)

	if err != nil || data == nil {
		return
	}

	//resp.Features.TargetCurrencies = data["rates"].(map[string]float64)

	rawRates, ok := data["rates"].(map[string]interface{})
	if !ok {
		return
	}

	rates := make(map[string]float64)

	for k, v := range rawRates {
		val, ok := v.(float64)
		if !ok {
			continue
		}
		rates[k] = val
	}

	resp.Features.TargetCurrencies = rates
}

/*
applyAirQualityFeatures populates PM2.5 / PM10 data and AQI category.
If air-quality data cannot be retrieved, the assignment-specific fallback
values -1 / -1 / "unknown" are returned.

Have to bypass cache for airquality to get values
*/
/*
func (s *DashboardService) applyAirQualityFeatures(
	ctx context.Context,
	resp *structs.DashboardResponse,
	reg *structs.Registration,
	countryData *structs.CountryData,
) {
	if !reg.Features.AirQuality {
		return
	}

	//aq, err := s.AirQuality.GetAirQuality(ctx, countryData.Latitude, countryData.Longitude)

	data, err := s.Cache.FetchAir(ctx, s, countryData.Latitude, countryData.Longitude, constants.AirTTL)

	if err != nil || data == nil {
		resp.Features.AirQuality = &structs.AirQuality{
			PM25:  -1,
			PM10:  -1,
			Level: "unknown",
		}
		return
	}

	pm25, ok1 := calcutil.GetFloat(data, "pm25")
	pm10, ok2 := calcutil.GetFloat(data, "pm10")
	level, ok3 := calcutil.GetString(data, "level")

	if !ok1 || !ok2 || !ok3 {
		resp.Features.AirQuality = &structs.AirQuality{
			PM25:  -1,
			PM10:  -1,
			Level: "unknown",
		}
		return
	}

	resp.Features.AirQuality = &structs.AirQuality{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}
}
*/

func (s *DashboardService) applyAirQualityFeatures(
	ctx context.Context,
	resp *structs.DashboardResponse,
	reg *structs.Registration,
	countryData *structs.CountryData,
) {
	if !reg.Features.AirQuality {
		return
	}

	aq, err := s.AirQuality.GetAirQuality(ctx, countryData.Latitude, countryData.Longitude)
	log.Printf("direct OpenAQ result: aq=%+v err=%v", aq, err)

	if err != nil || aq == nil {
		resp.Features.AirQuality = &structs.AirQuality{
			PM25:  -1,
			PM10:  -1,
			Level: "unknown",
		}
		return
	}

	resp.Features.AirQuality = &structs.AirQuality{
		PM25:  aq.PM25,
		PM10:  aq.PM10,
		Level: aq.Level,
	}
}
