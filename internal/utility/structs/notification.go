package structs

// NotificationRequest represents a webhook registration request.
// Supports lifecycle events (REGISTER, CHANGE, DELETE, INVOKE)
// and THRESHOLD event
type WebhookRegistration struct {
	ID        string          `json:"id,omitempty" firestore:"-"`
	URL       string          `json:"url" firestore:"url"`
	Country   string          `json:"country" firestore:"country"`
	Event     string          `json:"event" firestore:"event"`
	Threshold *Threshold 	  `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

// ThresholdEvent represents the conditions for a threshold-based webhook request.
// (Extended fields)
type Threshold struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator,omitempty" firestore:"operator,omitempty"`
	Value    *float64 `json:"value,omitempty" firestore:"value,omitempty"`

	// For compound thresholds
	LowerOperator string  `json:"lowerOperator,omitempty" firestore:"lowerOperator,omitempty"`
	LowerValue    *float64 `json:"lowerValue,omitempty" firestore:"lowerValue,omitempty"`
	UpperOperator string  `json:"upperOperator,omitempty" firestore:"upperOperator,omitempty"`
	UpperValue    *float64 `json:"upperValue,omitempty" firestore:"upperValue,omitempty"`
}

// WebhookPayload 
type WebhookPayload struct {
	ID 		string `json:"id"`
	Country string `json:"country"`
	Event 	string `json:"event"`
	Time 	string `json:"time"`
	Details *WebhookDetails `json:"details,omitempty"`
}

// WebhookDetails represents additional information for a webhook payload, especially for threshold events.
type WebhookDetails struct {
	Field 			string `json:"field,omitempty"`
	Operator 		string `json:"operator,omitempty"`
	Threshold 	  	*float64 `json:"threshold,omitempty"`

	LowerOperator 	string `json:"lowerOperator,omitempty"`
	LowerValue 	  	*float64 `json:"lowerValue,omitempty"`
	UpperOperator 	string `json:"upperOperator,omitempty"`
	UpperValue 	  	*float64 `json:"upperValue,omitempty"`

	MeasuredValue 	float64 `json:"measuredValue"`
}
