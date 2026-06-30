package main

import (
	"assignment-2/handlers"
	"assignment-2/internal"
	"assignment-2/internal/clients"
	"assignment-2/internal/repository"
	"assignment-2/internal/services"
	"assignment-2/internal/utility/constants"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Loads local environment variables from .env during development using the godotenv library.
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found (this is expected in docker)")
	}

	// Extract PORT variable from the OS environment variables with, with 8080 as fallback for missing variable or local use.
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Instantiate the router
	router := http.NewServeMux()

	// Create a single shared Firestore client for the whole application.
	// This client is reused by repositories, handlers, and services that need persistence.
	client, err := internal.GetFirebaseClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Repositories handle Firestore persistence.
	registrationRepo := repository.NewFirestoreRegistrationRepository(client)
	authRepo := repository.NewAuthRepository(client)

	// API clients handle communication with external upstream services.
	countriesClient := clients.NewCountriesClient(constants.CountriesAPI)
	meteoClient := clients.NewMeteoClient(constants.OpenmeteoAPI)
	currencyClient := clients.NewCurrencyClient(constants.CurrencyAPI)
	openAQClient := clients.NewOpenAQClient(constants.OpenaqAPI)
	cacheService := services.NewCacheService(client)

	// Services contain business logic and orchestrate repositories + external clients.
	authService := services.NewAuthService(authRepo)
	dashboardService := services.NewDashboardService(
		registrationRepo,
		countriesClient,
		meteoClient,
		currencyClient,
		openAQClient,
		cacheService,
		client,
	)

	registrationService := services.NewRegistrationService(
		registrationRepo,
		client,
	)

	// Handler bundles shared dependencies used by HTTP handlers.
	handler := &handlers.Handler{
		Client:              client,
		DashboardService:    dashboardService,
		AuthService:         authService,
		RegistrationService: registrationService,
	}

	// Public endpoints.
	router.HandleFunc("/envdash/v1/auth/", handler.AuthenticationHandler)
	router.HandleFunc("/envdash/v1/auth/{key}", handler.AuthenticationHandler)
	router.HandleFunc("/envdash/v1/status/", handler.StatusHandler)

	// Protected endpoints: require a valid X-API-Key header.
	// Endpoints for registration
	router.HandleFunc("/envdash/v1/registrations/", handler.AuthMiddleware(handler.RegistrationHandler))
	router.HandleFunc("/envdash/v1/registrations/{id}", handler.AuthMiddleware(handler.RegistrationHandler))
	// Endpoint for dashboard
	router.HandleFunc("/envdash/v1/dashboards/{id}", handler.AuthMiddleware(handler.DashboardHandler))
	// Endpoints for notification
	router.HandleFunc("/envdash/v1/notifications/", handler.AuthMiddleware(handler.NotificationHandler))
	router.HandleFunc("/envdash/v1/notifications/{id}", handler.AuthMiddleware(handler.NotificationHandler))

	// Track process start time for the status endpoint uptime calculation.
	handlers.StartTime = time.Now()

	// Start HTTP server
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, router))
}
