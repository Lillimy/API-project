package services

import (
	"context"
	"errors"
	"testing"

	"assignment-2/internal/clients"
	"assignment-2/internal/repository"
	"assignment-2/internal/utility/structs"
)

// fakeRegistrationRepo mocks registration repository behavior
type fakeRegistrationRepo struct {
	reg   *structs.Registration
	err   error
	list  []structs.Registration
	count int
}

// Unused in these tests
func (f *fakeRegistrationRepo) CreateRegistration(ctx context.Context, reg structs.Registration) (string, error) {
	return "", nil
}

// Returns configured registration lookup result
func (f *fakeRegistrationRepo) GetRegistration(ctx context.Context, id string) (*structs.Registration, error) {
	return f.reg, f.err
}

// Unused in these tests
func (f *fakeRegistrationRepo) ListRegistrations(ctx context.Context) ([]structs.Registration, error) {
	return f.list, nil
}

// Unused in these tests
func (f *fakeRegistrationRepo) UpdateRegistration(ctx context.Context, id string, reg structs.Registration) error {
	return nil
}

// Unused in these tests
func (f *fakeRegistrationRepo) DeleteRegistration(ctx context.Context, id string) error {
	return nil
}

// Unused in these tests
func (f *fakeRegistrationRepo) CountRegistrations(ctx context.Context) (int, error) {
	return f.count, nil
}

// fakeCountriesClient mocks country lookup behavior
type fakeCountriesClient struct {
	data *structs.CountryData
	err  error
}

// Returns configured ISO lookup result
func (f *fakeCountriesClient) GetByISO(ctx context.Context, iso string) (*structs.CountryData, error) {
	return f.data, f.err
}

// Returns configured name lookup result
func (f *fakeCountriesClient) GetByName(ctx context.Context, name string) (*structs.CountryData, error) {
	return f.data, f.err
}

// fakeMeteoClient mocks weather lookup behavior
type fakeMeteoClient struct {
	data *clients.WeatherData
	err  error
}

// Returns configured weather result
func (f *fakeMeteoClient) GetWeather(ctx context.Context, lat, lon float64) (*clients.WeatherData, error) {
	return f.data, f.err
}

// fakeCurrencyClient mocks currency lookup behavior
type fakeCurrencyClient struct {
	rates map[string]float64
	err   error
}

// Returns configured currency rates
func (f *fakeCurrencyClient) GetRates(ctx context.Context, base string, targets []string) (map[string]float64, error) {
	return f.rates, f.err
}

// fakeAirQualityClient mocks air quality lookup behavior
type fakeAirQualityClient struct {
	data *clients.AirQualityData
	err  error
}

// Returns configured air quality result
func (f *fakeAirQualityClient) GetAirQuality(ctx context.Context, lat, lon float64) (*clients.AirQualityData, error) {
	return f.data, f.err
}

/*
newTestDashboardService creates a DashboardService with fake dependencies
*/
func newTestDashboardService(repo RegistrationRepository, countries CountryResolver) *DashboardService {
	return NewDashboardService(
		repo,
		countries,
		&fakeMeteoClient{},
		&fakeCurrencyClient{},
		&fakeAirQualityClient{},
		nil, // cache
		nil, // firestore client
	)
}

/*
TestDashboardService_GetDashboard_CountryFields verifies:
- country data is resolved by name
- enabled country fields are populated
- last retrieval is set
*/
func TestDashboardService_GetDashboard_CountryFields(t *testing.T) {
	repo := &fakeRegistrationRepo{
		reg: &structs.Registration{
			Country: "Norway",
			Features: structs.Features{
				Capital:          true,
				Coordinates:      true,
				Population:       true,
				Area:             true,
				Temperature:      false,
				Precipitation:    false,
				AirQuality:       false,
				TargetCurrencies: nil,
			},
		},
	}

	countries := &fakeCountriesClient{
		data: &structs.CountryData{
			Name:       "Norway",
			ISOCode:    "NO",
			Capital:    "Oslo",
			Latitude:   62.0,
			Longitude:  10.0,
			Population: 5379475,
			Area:       323802.0,
		},
	}

	service := newTestDashboardService(repo, countries)

	got, err := service.GetDashboard(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Validate populated fields
	if got.Country != "Norway" {
		t.Fatalf("got country %q, want Norway", got.Country)
	}
	if got.ISOCode != "NO" {
		t.Fatalf("got iso %q, want NO", got.ISOCode)
	}
	if got.Features.Capital == nil || *got.Features.Capital != "Oslo" {
		t.Fatalf("capital not populated correctly")
	}
	if got.Features.Coordinates == nil {
		t.Fatalf("coordinates not populated")
	}
	if got.Features.Coordinates.Latitude != 62.0 || got.Features.Coordinates.Longitude != 10.0 {
		t.Fatalf("coordinates not populated correctly")
	}
	if got.Features.Population == nil || *got.Features.Population != 5379475 {
		t.Fatalf("population not populated correctly")
	}
	if got.Features.Area == nil || *got.Features.Area != 323802.0 {
		t.Fatalf("area not populated correctly")
	}
	if got.LastRetrieval == "" {
		t.Fatalf("lastRetrieval should not be empty")
	}
}

/*
TestDashboardService_GetDashboard_ResolveCountryByISOWithoutCache verifies:
- country data is resolved by ISO code
- enabled fields are populated without cache
*/
func TestDashboardService_GetDashboard_ResolveCountryByISOWithoutCache(t *testing.T) {
	repo := &fakeRegistrationRepo{
		reg: &structs.Registration{
			IsoCode: "NO",
			Features: structs.Features{
				Capital:          true,
				Coordinates:      false,
				Population:       false,
				Area:             false,
				Temperature:      false,
				Precipitation:    false,
				AirQuality:       false,
				TargetCurrencies: nil,
			},
		},
	}

	countries := &fakeCountriesClient{
		data: &structs.CountryData{
			Name:       "Norway",
			ISOCode:    "NO",
			Capital:    "Oslo",
			Latitude:   62.0,
			Longitude:  10.0,
			Population: 5379475,
			Area:       323802.0,
		},
	}

	service := newTestDashboardService(repo, countries)

	got, err := service.GetDashboard(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Validate resolved country fields
	if got.Country != "Norway" {
		t.Fatalf("got country %q, want Norway", got.Country)
	}
	if got.ISOCode != "NO" {
		t.Fatalf("got iso %q, want NO", got.ISOCode)
	}
	if got.Features.Capital == nil || *got.Features.Capital != "Oslo" {
		t.Fatalf("capital not populated correctly")
	}
}

/*
TestDashboardService_GetDashboard_RegistrationNotFound verifies:
- missing registrations return ErrRegistrationNotFound
*/
func TestDashboardService_GetDashboard_RegistrationNotFound(t *testing.T) {
	repo := &fakeRegistrationRepo{
		reg: nil,
		err: nil,
	}

	service := newTestDashboardService(repo, &fakeCountriesClient{})

	_, err := service.GetDashboard(context.Background(), "missing-id")
	if !errors.Is(err, repository.ErrRegistrationNotFound) {
		t.Fatalf("got error %v, want ErrRegistrationNotFound", err)
	}
}

/*
TestDashboardService_GetDashboard_RegistrationRepoError verifies:
- repository errors are returned unchanged
*/
func TestDashboardService_GetDashboard_RegistrationRepoError(t *testing.T) {
	wantErr := context.DeadlineExceeded

	repo := &fakeRegistrationRepo{
		reg: nil,
		err: wantErr,
	}

	service := newTestDashboardService(repo, &fakeCountriesClient{})

	_, err := service.GetDashboard(context.Background(), "abc123")
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}

/*
TestDashboardService_GetDashboard_DisabledFieldsRemainNil verifies:
- disabled features remain nil in the response
*/
func TestDashboardService_GetDashboard_DisabledFieldsRemainNil(t *testing.T) {
	repo := &fakeRegistrationRepo{
		reg: &structs.Registration{
			Country: "Norway",
			Features: structs.Features{
				Capital:          false,
				Coordinates:      false,
				Population:       false,
				Area:             false,
				Temperature:      false,
				Precipitation:    false,
				AirQuality:       false,
				TargetCurrencies: nil,
			},
		},
	}

	countries := &fakeCountriesClient{
		data: &structs.CountryData{
			Name:       "Norway",
			ISOCode:    "NO",
			Capital:    "Oslo",
			Latitude:   62.0,
			Longitude:  10.0,
			Population: 5379475,
			Area:       323802.0,
		},
	}

	service := newTestDashboardService(repo, countries)

	got, err := service.GetDashboard(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Validate disabled fields remain nil
	if got.Features.Capital != nil {
		t.Fatal("expected capital to be nil")
	}
	if got.Features.Coordinates != nil {
		t.Fatal("expected coordinates to be nil")
	}
	if got.Features.Population != nil {
		t.Fatal("expected population to be nil")
	}
	if got.Features.Area != nil {
		t.Fatal("expected area to be nil")
	}
	if got.Features.Temperature != nil {
		t.Fatal("expected temperature to be nil")
	}
	if got.Features.Precipitation != nil {
		t.Fatal("expected precipitation to be nil")
	}
	if got.Features.AirQuality != nil {
		t.Fatal("expected air quality to be nil")
	}
	if got.Features.TargetCurrencies != nil {
		t.Fatal("expected target currencies to be nil")
	}
}

/*
TestDashboardService_GetDashboard_InvalidRegistrationMissingCountryAndISO verifies:
- registrations without country and isoCode return an error
*/
func TestDashboardService_GetDashboard_InvalidRegistrationMissingCountryAndISO(t *testing.T) {
	repo := &fakeRegistrationRepo{
		reg: &structs.Registration{
			Features: structs.Features{
				Capital:          true,
				Coordinates:      false,
				Population:       false,
				Area:             false,
				Temperature:      false,
				Precipitation:    false,
				AirQuality:       false,
				TargetCurrencies: nil,
			},
		},
	}

	service := newTestDashboardService(repo, &fakeCountriesClient{})

	_, err := service.GetDashboard(context.Background(), "abc123")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "registration missing country and isoCode" {
		t.Fatalf("got error %q, want registration missing country and isoCode", err.Error())
	}
}

/*
TestDashboardService_GetDashboard_CountryLookupError verifies:
- country lookup errors are returned unchanged
*/
func TestDashboardService_GetDashboard_CountryLookupError(t *testing.T) {
	wantErr := errors.New("countries API unavailable")

	repo := &fakeRegistrationRepo{
		reg: &structs.Registration{
			Country: "Norway",
			Features: structs.Features{
				Capital:          true,
				Coordinates:      false,
				Population:       false,
				Area:             false,
				Temperature:      false,
				Precipitation:    false,
				AirQuality:       false,
				TargetCurrencies: nil,
			},
		},
	}

	countries := &fakeCountriesClient{
		data: nil,
		err:  wantErr,
	}

	service := newTestDashboardService(repo, countries)

	_, err := service.GetDashboard(context.Background(), "abc123")
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}
