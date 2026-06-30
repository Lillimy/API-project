package handlers

import (
	"assignment-2/internal/services"

	"cloud.google.com/go/firestore"
	//"google.golang.org/api/iterator"
)

// Handler holds shared dependencies
type Handler struct {
	Client           *firestore.Client
	DashboardService *services.DashboardService
}
