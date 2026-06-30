package handlers

import (
	"assignment-2/internal/repository"
	"errors"
	"log"
	"net/http"

	"assignment-2/internal/utility/response"
)

/*
DashboardHandler handles GET /envdash/v1/dashboards/{id}.
It retrieves a populated dashboard for the given registration ID.
On success, it also triggers the INVOKE lifecycle webhook event.
*/
func (h *Handler) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	// Only GET is supported for dashboard retrieval.
	if r.Method != http.MethodGet {
		response.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract the registration ID from the route.
	id := r.PathValue("id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "missing dashboard id")
		return
	}

	// The dashboard service must be configured at startup.
	if h.DashboardService == nil {
		log.Printf("dashboard handler called without configured dashboard service")
		response.WriteError(w, http.StatusInternalServerError, "dashboard service not configured")
		return
	}

	// Build the dashboard from stored registration data and live upstream data.
	result, err := h.DashboardService.GetDashboard(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrRegistrationNotFound) {
			log.Printf("dashboard request failed: registration not found for id=%s", id)
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}

		log.Printf("dashboard request failed for id=%s: %v", id, err)
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve dashboard")
		return
	}

	response.WriteJSON(w, http.StatusOK, result)
}
