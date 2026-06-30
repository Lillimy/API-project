package repository

import (
	"testing"
	"context"

	"assignment-2/internal/utility/structs"
	"assignment-2/internal/utility/constants"
)

func TestCreateNotification(t *testing.T)	{
	client := setupFirestoreTestClient(t)
	defer client.Close()

	cleanupCollection(t, client, constants.NotificationCollection)
	defer cleanupCollection(t, client, constants.NotificationCollection)

	ctx := context.Background()

	reg := structs.WebhookRegistration{
		URL: "http://example.com/webhook",
		Country: "NO",
		Event: "INVOKE",
	}

	id, err := CreateNotification(ctx, client, reg)
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	if id == "" {
		t.Fatal("Expected non-empty ID")
	}

	got, err := GetNotificationByID(ctx, client, id)
	if err != nil {
		t.Fatalf("Failed to get notification: %v", err)
	}

	if got.URL != reg.URL {
		t.Errorf("Got URL %q, want %q", got.URL, reg.URL)
	}

	if got.Country != reg.Country {
		t.Errorf("Got Country %q, want %q", got.Country, reg.Country)
	}

	if got.Event != reg.Event {
		t.Errorf("Got Event %q, want %q", got.Event, reg.Event)
	}
}

func TestGetNotificationByID(t *testing.T) {
	client := setupFirestoreTestClient(t)
	defer client.Close()

	cleanupCollection(t, client, constants.NotificationCollection)
	defer cleanupCollection(t, client, constants.NotificationCollection)

	ctx := context.Background()

	reg := structs.WebhookRegistration{
		URL: "http://example.com/webhook",
		Country: "NO",
		Event: "INVOKE",
	}

	id, err := CreateNotification(ctx, client, reg)
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	got, err := GetNotificationByID(ctx, client, id)
	if err != nil {
		t.Fatalf("Failed to get notification by ID: %v", err)
	}

	if got.ID != id {
		t.Errorf("Got ID %q, want %q", got.ID, id)
	}

	if got.URL != reg.URL {
		t.Errorf("Got URL %q, want %q", got.URL, reg.URL)
	}

	if got.Country != reg.Country {
		t.Errorf("Got Country %q, want %q", got.Country, reg.Country)
	}

	if got.Event != reg.Event {
		t.Errorf("Got Event %q, want %q", got.Event, reg.Event)
	}

}


func TestGetAllNotifications(t *testing.T)	{
	client := setupFirestoreTestClient(t)
	defer client.Close()

	cleanupCollection(t, client, constants.NotificationCollection)
	defer cleanupCollection(t, client, constants.NotificationCollection)

	ctx := context.Background()

	_, err := CreateNotification(ctx, client, structs.WebhookRegistration{
		URL: "http://example.com/webhook1",
		Country: "NO",
		Event: "INVOKE",
	})
	if err != nil {
		t.Fatalf("Failed to create first notification: %v", err)
	}

	_, err = CreateNotification(ctx, client, structs.WebhookRegistration{
		URL: "http://example.com/webhook2",
		Country: "SE",
		Event: "REGISTER",
	})
	if err != nil {
		t.Fatalf("Failed to create second notification: %v", err)
	}

	all, err := GetAllNotifications(ctx, client)
	if err != nil {
		t.Fatalf("Failed to get all notifications: %v", err)
	}

	if len(all) != 2 {
		t.Fatalf("Got %d notifications, want 2", len(all))
	}

}
func TestDeleteNotification(t *testing.T) {
	client := setupFirestoreTestClient(t)
	defer client.Close()

	cleanupCollection(t, client, constants.NotificationCollection)
	defer cleanupCollection(t, client, constants.NotificationCollection)

	ctx := context.Background()

	id, err := CreateNotification(ctx, client, structs.WebhookRegistration{
		URL: "http://example.com/webhook",
		Country: "NO",
		Event: "INVOKE",
	})
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	err = DeleteNotification(ctx, client, id)
	if err != nil {
		t.Fatalf("Failed to delete notification: %v", err)
	}

	_, err = GetNotificationByID(ctx, client, id)
	if err == nil {
		t.Fatal("Expected error after deletion, got nil")
	}
}

func TestGetNotificationByID_NotFound(t *testing.T) {
	client := setupFirestoreTestClient(t)
	defer client.Close()

	cleanupCollection(t, client, constants.NotificationCollection)
	defer cleanupCollection(t, client, constants.NotificationCollection)

	ctx := context.Background()

	_, err := GetNotificationByID(ctx, client, "does not exist")
	if err == nil {
		t.Fatal("Expected error for non-existent ID, got nil")
	}

}