package services

import (
	"context"
	"errors"
	"log"
	"time"

	"assignment-2/internal/repository"
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"

	"cloud.google.com/go/firestore"
)

/*
Ensure that a webhook registration request is valid before storing it in the database.
*/
func ValidateNotification(req structs.WebhookRegistration) error {
	// URL must exist
	if req.URL == "" {
		return errors.New("URL is required")
	}

	// Check event type
	switch req.Event {
	case constants.EventRegister,
		constants.EventChange,
		constants.EventDelete,
		constants.EventInvoke:

		// Threshold details should not be provided for lifecycle events
		if req.Threshold != nil {
			return errors.New("Threshold is only applicable for THRESHOLD events")
		}

	case constants.EventThreshold:
		// Threshold details must be provided for THRESHOLD events
		if req.Threshold == nil {
			return errors.New("Threshold details are required for THRESHOLD events")
		}

		// Validate threshold fields
		switch req.Threshold.Field {
		case "pm25", "pm10", "temperature", "precipitation":
		default:
			return errors.New("Invalid threshold field")
		}

		// Simple threshold
		if req.Threshold.Operator != "" || req.Threshold.Value != nil {
			if req.Threshold.Operator == "" || req.Threshold.Value == nil {
				return errors.New("Both operator and value are required for simple threshold")
			}
			if !isValidOperator(req.Threshold.Operator) {
				return errors.New("Invalid threshold operator")
			}
		}

		// Lower bound
		if req.Threshold.LowerOperator != "" || req.Threshold.LowerValue != nil {
			if req.Threshold.LowerOperator == "" || req.Threshold.LowerValue == nil {
				return errors.New("Both lowerOperator and lowerValue are required")
			}
			if !isValidOperator(req.Threshold.LowerOperator) {
				return errors.New("Invalid lowerOperator")
			}
		}

		// Upper bound
		if req.Threshold.UpperOperator != "" || req.Threshold.UpperValue != nil {
			if req.Threshold.UpperOperator == "" || req.Threshold.UpperValue == nil {
				return errors.New("Both upperOperator and upperValue are required")
			}
			if !isValidOperator(req.Threshold.UpperOperator) {
				return errors.New("Invalid upperOperator")
			}
		}

		// At least simple threshold or one bound must be provided
		hasSingle := req.Threshold.Operator != "" && req.Threshold.Value != nil
		hasLower := req.Threshold.LowerOperator != "" && req.Threshold.LowerValue != nil
		hasUpper := req.Threshold.UpperOperator != "" && req.Threshold.UpperValue != nil

		if !hasSingle && !hasLower && !hasUpper {
			return errors.New("Threshold must define either operator/value or lower/upper bounds")
		}

		if hasSingle && (hasLower || hasUpper) {
			return errors.New("Use either simple threshold or compound bounds")
		}

	default:
		return errors.New("Invalid event type")
	}

	return nil
}

func isValidOperator(op string) bool {
	switch op {
	case ">", "<", ">=", "<=":
		return true
	default:
		return false
	}
}

/*
Sends webhook notifications for lifecycle events
*/
func TriggerLifecycleEvent(ctx context.Context, client *firestore.Client, event string, country string) error {
	// Get all notifications
	notifications, err := repository.GetAllNotifications(ctx, client)
	if err != nil {
		return err
	}

	for _, n := range notifications {
		// Check event type
		if n.Event != event {
			continue
		}

		// Check country match
		if n.Country != "" && n.Country != country {
			continue
		}

		// Make payload
		payload := structs.WebhookPayload{
			ID:      n.ID,
			Country: country,
			Event:   event,
			Time:    time.Now().Format("20060102 15:04"),
		}

		// Send webhook
		err := SendWebhook(n.URL, payload)
		if err != nil {
			log.Println("Failed to send webhook:", err)
			continue
		}
	}

	return nil
}

/*
Evaluates all threshold-based webhooks and sends notifications
*/
func TriggerThresholdEvent(ctx context.Context, client *firestore.Client, country string, field string, measuredValue float64) error {
	// Get all notifications
	notifications, err := repository.GetAllNotifications(ctx, client)
	if err != nil {
		return err
	}

	for _, n := range notifications {
		if n == nil {
			continue
		}

		// Check event type
		if n.Event != constants.EventThreshold {
			continue
		}

		// Check country match
		// Empty country means match all
		if n.Country != "" && n.Country != country {
			continue
		}

		if n.Threshold == nil {
			continue
		}

		if n.Threshold.Field != field {
			continue
		}

		if !MatchesCompoundThreshold(n.Threshold, measuredValue) {
			continue
		}

		payload := structs.WebhookPayload{
			ID:      n.ID,
			Country: country,
			Event:   constants.EventThreshold,
			Time:    time.Now().Format("20060102 15:04"),
			Details: buildThresholdDetails(n.Threshold, measuredValue),
		}

		if err := SendWebhook(n.URL, payload); err != nil {
			log.Printf("Failed to send threshold webhook %s: %v", n.ID, err)
			continue
		}
	}

	return nil
}

/*
Constructs the details section of a threshold webhook payload
*/
func buildThresholdDetails(t *structs.Threshold, measuredValue float64) *structs.WebhookDetails {
	if t == nil {
		return nil
	}

	details := &structs.WebhookDetails{
		Field:         t.Field,
		MeasuredValue: measuredValue,
	}

	// Simple threshold
	if t.Operator != "" && t.Value != nil {
		details.Operator = t.Operator
		details.Threshold = t.Value
	}

	// Compound threshold
	if t.LowerOperator != "" && t.LowerValue != nil {
		details.LowerOperator = t.LowerOperator
		details.LowerValue = t.LowerValue
	}

	if t.UpperOperator != "" && t.UpperValue != nil {
		details.UpperOperator = t.UpperOperator
		details.UpperValue = t.UpperValue
	}

	return details

}
