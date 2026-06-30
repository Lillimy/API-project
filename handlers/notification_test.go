package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"assignment-2/internal/repository"
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"

	"cloud.google.com/go/firestore"
)

func newTestFirestoreClient(t *testing.T) *firestore.Client {
	t.Helper()

	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("skipping firestore-dependent test: FIRESTORE_EMULATOR_HOST not set")
	}

	client, err := firestore.NewClient(context.Background(), "assignment-2-test")
	if err != nil {
		t.Fatalf("Failed to get Firestore client: %v", err)
	}

	return client
}

func clearNotificationCollection(t *testing.T, ctx context.Context, client *firestore.Client) {
	t.Helper()

	iter := client.Collection(constants.NotificationCollection).Documents(ctx)
	docs, err := iter.GetAll()
	if err != nil {
		t.Fatalf("failed to list notifications for cleanup: %v", err)
	}

	for _, doc := range docs {
		if _, err := doc.Ref.Delete(ctx); err != nil {
			t.Fatalf("failed to delete notification %q during cleanup: %v", doc.Ref.ID, err)
		}
	}
}

func TestNotificationHandler_Post(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	clearNotificationCollection(t, context.Background(), client)

	h := &Handler{Client: client}

	body := `{
		"url": "https://example.com/webhook",
		"country": "NO",
		"event": "INVOKE"
	}`

	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/notifications", http.NoBody)
	req = httptest.NewRequest(http.MethodPost, "/envdash/v1/notifications", nil)
	req.Body = ioNopCloserFromString(body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusCreated)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["id"] == "" {
		t.Fatal("expected notification id in response")
	}
}

func TestNotificationHandler_GetAll(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	clearNotificationCollection(t, context.Background(), client)

	_, err := repository.CreateNotification(context.Background(), client, structs.WebhookRegistration{
		URL:     "https://example.com/webhook",
		Country: "NO",
		Event:   "INVOKE",
	})
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/notifications", nil)
	rr := httptest.NewRecorder()

	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusOK)
	}

	var notifications []*structs.WebhookRegistration
	if err := json.NewDecoder(rr.Body).Decode(&notifications); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(notifications) == 0 {
		t.Fatal("expected at least one notification")
	}
}

func TestNotificationHandler_GetByID(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	clearNotificationCollection(t, context.Background(), client)

	id, err := repository.CreateNotification(context.Background(), client, structs.WebhookRegistration{
		URL:     "https://example.com/webhook",
		Country: "NO",
		Event:   "INVOKE",
	})
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/notifications/"+id, nil)
	req.SetPathValue("id", id)

	rr := httptest.NewRecorder()
	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusOK)
	}

	var got structs.WebhookRegistration
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.ID != id {
		t.Fatalf("got id %q want %q", got.ID, id)
	}
	if got.URL != "https://example.com/webhook" {
		t.Fatalf("got url %q want %q", got.URL, "https://example.com/webhook")
	}
}

func TestNotificationHandler_Delete(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	clearNotificationCollection(t, context.Background(), client)

	id, err := repository.CreateNotification(context.Background(), client, structs.WebhookRegistration{
		URL:     "https://example.com/webhook",
		Country: "NO",
		Event:   "INVOKE",
	})
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodDelete, "/envdash/v1/notifications/"+id, nil)
	req.SetPathValue("id", id)

	rr := httptest.NewRecorder()
	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusNoContent)
	}

	_, err = repository.GetNotificationByID(context.Background(), client, id)
	if err == nil {
		t.Fatal("expected notification to be deleted")
	}
}

func TestNotificationHandler_MethodNotAllowed(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodPut, "/envdash/v1/notifications", nil)
	rr := httptest.NewRecorder()

	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusMethodNotAllowed)
	}
}

func TestNotificationHandler_Post_InvalidJSON(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/notifications", nil)
	req.Body = ioNopCloserFromString(`{bad json}`)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestNotificationHandler_Post_InvalidNotification(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	h := &Handler{Client: client}

	body := `{
		"url": "",
		"country": "NO",
		"event": "INVOKE"
	}`

	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/notifications", nil)
	req.Body = ioNopCloserFromString(body)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	h.NotificationHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestNotificationHandler_GetByID_MissingID(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/notifications", nil)
	rr := httptest.NewRecorder()

	h.handleGetNotificationByID(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestNotificationHandler_Delete_MissingID(t *testing.T) {
	client := newTestFirestoreClient(t)
	defer client.Close()

	h := &Handler{Client: client}

	req := httptest.NewRequest(http.MethodDelete, "/envdash/v1/notifications", nil)
	rr := httptest.NewRecorder()

	h.handleDeleteNotification(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got status %d want %d", rr.Code, http.StatusBadRequest)
	}
}

// Small helper to avoid pulling in extra packages just for strings.NewReader + io.NopCloser.
type stringReadCloser struct {
	data []byte
	pos  int
}

func ioNopCloserFromString(s string) *stringReadCloser {
	return &stringReadCloser{data: []byte(s)}
}

func (r *stringReadCloser) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, ioEOF{}
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func (r *stringReadCloser) Close() error { return nil }

type ioEOF struct{}

func (ioEOF) Error() string { return "EOF" }
