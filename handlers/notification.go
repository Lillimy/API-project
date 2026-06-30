package handlers

import (
	"encoding/json"
	"net/http"

	"assignment-2/internal/repository"
	"assignment-2/internal/services"
	"assignment-2/internal/utility/response"
	"assignment-2/internal/utility/structs"
)

/*
Main handler for /notification endpoint, supports POST, GET and DELETE methods.
- POST: Create a new webhook registration
- GET: Retrieve all webhook registrations or a specific one by ID (if provided)
- DELETE: Remove a webhook registration by ID
*/
func (h *Handler) NotificationHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.handleCreateNotification(w, r)
	case http.MethodGet:
		id := r.PathValue("id")
		if id == "" {
			h.handleGetNotifications(w, r)
		} else {
			h.handleGetNotificationByID(w, r)
		}
	case http.MethodDelete:
		h.handleDeleteNotification(w, r)
	default:
		response.WriteError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

/*
Dedicated handler for POST requests to create a new webhook registration.
It only registers future subscriptions
Does not trigger any immediate webhook calls
*/
func (h *Handler) handleCreateNotification(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req structs.WebhookRegistration
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate the request
	if err := services.ValidateNotification(req); err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create the notification in Firestore
	id, err := repository.CreateNotification(r.Context(), h.Client, req)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to store notification")
		return
	}

	// Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"id": id,
	})

}

/*
Dedicated handler for GET requests
  - Retrieve a specific webhook registration by ID
*/
func (h *Handler) handleGetNotificationByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "Missing notification ID")
		return
	}

	notification, err := repository.GetNotificationByID(r.Context(), h.Client, id)
	if err != nil {
		response.WriteError(w, http.StatusNotFound, "Notification not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(notification)
}

/*
Dedicated handler for GET requests
- List all registered webhooks
*/
func (h *Handler) handleGetNotifications(w http.ResponseWriter, r *http.Request) {
	notifications, err := repository.GetAllNotifications(r.Context(), h.Client)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve notifications")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(notifications)

}

/*
- Delete a webhook registration by ID
- Returns 204 No Content on success
*/
func (h *Handler) handleDeleteNotification(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "Missing notification ID")
		return
	}

	err := repository.DeleteNotification(r.Context(), h.Client, id)
	if err != nil {
		response.WriteError(w, http.StatusNotFound, "Notification not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
