package repository

import (
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
	"context"
	"errors"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

/*
File is responsible for all persistence operations related to webhook registrations
Used firestore as storage backend
Functions include:
- Create new webhook registration
- Retrieve a webhook registration by ID
- Retrieve all webhook registrations
- Delete a webhook registration by ID
*/

/*
Stores a new webhook registration in Firestore
*/
func CreateNotification(ctx context.Context, client *firestore.Client, n structs.WebhookRegistration) (string, error) {
	ref, _, err := client.Collection(constants.NotificationCollection).Add(ctx, map[string]interface{}{
		"url":       n.URL,
		"country":   n.Country,
		"event":     n.Event,
		"threshold": n.Threshold,
	})

	if err != nil {
		return "", err
	}

	return ref.ID, nil
}

/*
Retrieves a webhook registration by ID from Firestore
*/
func GetNotificationByID(ctx context.Context, client *firestore.Client, id string) (*structs.WebhookRegistration, error) {
	doc, err := client.Collection(constants.NotificationCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var n structs.WebhookRegistration
	if err := doc.DataTo(&n); err != nil {
		return nil, err
	}
	n.ID = doc.Ref.ID

	return &n, nil
}

/*
Retrieves all webhook registrations from Firestore
*/
func GetAllNotifications(ctx context.Context, client *firestore.Client) ([]*structs.WebhookRegistration, error) {
	iter := client.Collection(constants.NotificationCollection).Documents(ctx)
	defer iter.Stop()

	var notifications []*structs.WebhookRegistration
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, err
		}

		var n structs.WebhookRegistration
		if err := doc.DataTo(&n); err != nil {
			return nil, err
		}

		n.ID = doc.Ref.ID
		notifications = append(notifications, &n)
	}

	return notifications, nil

}

/*
Deletes a webhook registration by ID from Firestore
*/
func DeleteNotification(ctx context.Context, client *firestore.Client, id string) error {
	_, err := client.Collection(constants.NotificationCollection).Doc(id).Delete(ctx)
	return err
}
