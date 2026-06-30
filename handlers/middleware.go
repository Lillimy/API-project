package handlers

import (
	"errors"
	"log"
	"net/http"

	"assignment-2/internal/repository"
	"assignment-2/internal/utility/response"
)

// AuthMiddleware protects endpoints that require a valid API key.
// Clients must provide the key in the X-API-Key header.
func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.AuthService == nil {
			log.Printf("auth middleware called without configured auth service")
			response.WriteError(w, http.StatusInternalServerError, "auth service not configured")
			return
		}

		key := r.Header.Get("X-API-Key")
		if key == "" {
			response.WriteError(w, http.StatusUnauthorized, "missing API key")
			return
		}

		err := h.AuthService.Validate(r.Context(), key)
		if err != nil {
			if errors.Is(err, repository.ErrAPIKeyNotFound) {
				log.Printf("auth middleware rejected invalid API key")
				response.WriteError(w, http.StatusForbidden, "invalid API key")
				return
			}

			log.Printf("auth middleware failed while validating API key: %v", err)
			response.WriteError(w, http.StatusInternalServerError, "failed to validate API key")
			return
		}

		next(w, r)
	}
}
