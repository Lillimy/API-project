package services

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendWebhook_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("got method %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("got Content-Type %s", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := SendWebhook(server.URL, map[string]string{"test": "ok"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
func TestSendWebhook_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	err := SendWebhook(server.URL, map[string]string{"test": "fail"})
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}
}
