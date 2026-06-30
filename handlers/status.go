package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/response"
	"assignment-2/internal/utility/structs"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

// StartTime is set at server startup and used to calculate uptime in /status/.
var StartTime time.Time
var upstreamChecker = checkUpstream
var meteoChecker = checkMeteo
var openAQChecker = checkOpenAQ
var currencyChecker = checkCurrency
var notificationDBChecker = checkNotificationDB

// StatusHandler reports the health of upstream services, Firestore notification
// storage, the number of registered webhooks, service version, and uptime.
func (h *Handler) StatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "only GET method is supported")
		return
	}

	// Use a short timeout so status checks do not block for too long if an upstream is slow.
	client := &http.Client{Timeout: 5 * time.Second}
	ctx := r.Context()

	// Probe all upstream dependencies.
	countriesCode := upstreamChecker(client, constants.CountriesAPI+"alpha/no")
	meteoCode := meteoChecker(client)
	openAQCode := openAQChecker(client)
	nominatimCode := upstreamChecker(client, constants.NominatimAPI+"status")
	currencyCode := currencyChecker(client)

	// Check Firestore availability and count registered webhooks.
	notificationDBCode, webhookCount := notificationDBChecker(ctx, h.Client)

	uptimeSeconds := int(time.Since(StartTime).Seconds())

	resp := structs.StatusResponse{
		RestCountriesAPI: countriesCode,
		OpenMeteo:        meteoCode,
		OpenAQ:           openAQCode,
		Nominatim:        nominatimCode,
		CurrenciesAPI:    currencyCode,
		NotificationsDB:  notificationDBCode,
		Webhooks:         webhookCount,
		Version:          constants.Version,
		Uptime:           uptimeSeconds,
	}

	// Return 500 if a critical dependency is unavailable.
	// If you treat OpenAQ as non-critical because the dashboard has fallback behavior,
	// remove openAQCode from this condition.
	status := http.StatusOK
	if countriesCode != http.StatusOK ||
		meteoCode != http.StatusOK ||
		openAQCode != http.StatusOK ||
		nominatimCode != http.StatusOK ||
		currencyCode != http.StatusOK ||
		notificationDBCode != http.StatusOK {
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("status: failed to encode response: %v", err)
	}
}

// checkUpstream performs a lightweight probe against an upstream URL and returns
// the resulting HTTP status code. If the upstream is unreachable, 503 is returned.
func checkUpstream(client *http.Client, url string) int {
	if url == "" {
		return http.StatusServiceUnavailable
	}

	req, err := http.NewRequest(http.MethodHead, url, nil)
	if err != nil {
		return http.StatusServiceUnavailable
	}

	req.Header.Set("User-Agent", "envdash-status-check/1.0")

	resp, err := client.Do(req)
	if err != nil {
		// Optional: log for debugging
		// log.Printf("status: failed request to %s: %v", url, err)
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// checkOpenAQ gets
// the resulting HTTP status code. If the upstream is unreachable, 503 is returned.
func checkOpenAQ(client *http.Client) int {
	req, err := http.NewRequest(
		http.MethodGet,
		"https://api.openaq.org/v3/locations?limit=1",
		nil,
	)
	if err != nil {
		return http.StatusServiceUnavailable
	}

	req.Header.Set("User-Agent", "envdash-status-check/1.0")
	req.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))

	resp, err := client.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// checkMeteo gets
// the resulting HTTP status code. If the upstream is unreachable, 503 is returned.
func checkMeteo(client *http.Client) int {
	resp, err := client.Get(
		"https://api.open-meteo.com/v1/forecast?latitude=59&longitude=10&hourly=temperature_2m",
	)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// checkCurrency gets
// the resulting HTTP status code. If the upstream is unreachable, 503 is returned.
func checkCurrency(client *http.Client) int {
	resp, err := client.Get(constants.CurrencyAPI + "NOK/SEK")
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// checkNotificationDB verifies Firestore availability for notifications and counts
// the number of stored webhook registrations.
func checkNotificationDB(ctx context.Context, client *firestore.Client) (int, int) {
	if client == nil {
		log.Printf("status: firestore client is nil")
		return http.StatusServiceUnavailable, 0
	}

	iter := client.Collection(constants.NotificationCollection).Documents(ctx)
	defer iter.Stop()

	count := 0
	for {
		_, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			log.Printf("status: failed to read notifications collection: %v", err)
			return http.StatusServiceUnavailable, 0
		}
		count++
	}

	return http.StatusOK, count
}
