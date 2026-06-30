package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"assignment-2/internal/utility/response"
)

// AuthRequest is the request body for creating a new API key.
type AuthRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

/*
AuthenticationHandler handles API key creation and revocation.
POST /auth/ creates a new key.
DELETE /auth/{key} revokes an existing key.
*/
func (h *Handler) AuthenticationHandler(w http.ResponseWriter, r *http.Request) {
	if h.AuthService == nil {
		log.Printf("authentication handler called without configured auth service")
		response.WriteError(w, http.StatusInternalServerError, "auth service not configured")
		return
	}

	switch r.Method {
	case http.MethodPost:
		h.handleCreateAPIKey(w, r)
	case http.MethodDelete:
		h.handleDeleteAPIKey(w, r)
	default:
		response.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

/*
handleCreateAPIKey handles API key creation requests.

Steps:
1. Decode JSON request body into AuthRequest struct
2. Trim whitespace and validate required fields
3. Call AuthService to register a new API key
4. Return the generated key and timestamp in the response

Errors:
- 400 Bad Request for invalid JSON or missing fields
- 500 Internal Server Error if key creation fails
*/
func (h *Handler) handleCreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("auth create failed: invalid JSON payload: %v", err)
		response.WriteError(w, http.StatusBadRequest, "invalid request")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)

	if req.Name == "" || req.Email == "" {
		response.WriteError(w, http.StatusBadRequest, "name and email must be provided")
		return
	}

	apiKey, err := h.AuthService.Register(r.Context(), req.Name, req.Email)
	if err != nil {
		log.Printf("auth create failed for email=%s: %v", req.Email, err)
		response.WriteError(w, http.StatusInternalServerError, "failed to create API key")
		return
	}

	response.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"key":       apiKey.Key,
		"createdAt": apiKey.CreatedAt,
	})
}

/*
handleDeleteAPIKey handles API key revocation requests.

Steps:
1. Extract API key from URL path
2. Validate that the key is provided
3. Call AuthService to delete the key
4. Return 204 No Content on success

Errors:
- 400 Bad Request if key is missing
- 404 Not Found if key does not exist
*/
func (h *Handler) handleDeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		response.WriteError(w, http.StatusBadRequest, "missing key")
		return
	}

	if err := h.AuthService.Delete(r.Context(), key); err != nil {
		log.Printf("auth delete failed for key=%s: %v", key, err)
		response.WriteError(w, http.StatusNotFound, "key not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
