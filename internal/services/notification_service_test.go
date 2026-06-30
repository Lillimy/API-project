package services

import (
	"testing"

	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
)

func floatPtr(v float64) *float64 {
	return &v
}

func TestValidateNotification(t *testing.T) {
	tests := []struct {
		name    string
		req     structs.WebhookRegistration
		wantErr bool
	}{
		{
			name: "valid lifecycle event without threshold",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventInvoke,
			},
			wantErr: false,
		},
		{
			name: "missing url",
			req: structs.WebhookRegistration{
				URL:     "",
				Country: "NO",
				Event:   constants.EventInvoke,
			},
			wantErr: true,
		},
		{
			name: "invalid event type",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   "INVALID",
			},
			wantErr: true,
		},
		{
			name: "lifecycle event with threshold should fail",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventRegister,
				Threshold: &structs.Threshold{
					Field:    "pm25",
					Operator: ">",
					Value:    floatPtr(35.0),
				},
			},
			wantErr: true,
		},
		{
			name: "threshold event missing threshold details",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
			},
			wantErr: true,
		},
		{
			name: "threshold event invalid field",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:    "humidity",
					Operator: ">",
					Value:    floatPtr(35.0),
				},
			},
			wantErr: true,
		},
		{
			name: "threshold event invalid operator",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:    "pm25",
					Operator: "!=",
					Value:    floatPtr(35.0),
				},
			},
			wantErr: true,
		},
		{
			name: "threshold event simple threshold missing value",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:    "pm25",
					Operator: ">",
				},
			},
			wantErr: true,
		},
		{
			name: "threshold event simple threshold missing operator",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field: "pm25",
					Value: floatPtr(35.0),
				},
			},
			wantErr: true,
		},
		{
			name: "valid simple threshold",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:    "pm25",
					Operator: ">",
					Value:    floatPtr(35.0),
				},
			},
			wantErr: false,
		},
		{
			name: "valid lower bound only",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					LowerOperator: ">=",
					LowerValue:    floatPtr(10.0),
				},
			},
			wantErr: false,
		},
		{
			name: "valid upper bound only",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					UpperOperator: "<=",
					UpperValue:    floatPtr(30.0),
				},
			},
			wantErr: false,
		},
		{
			name: "valid compound threshold",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					LowerOperator: ">=",
					LowerValue:    floatPtr(10.0),
					UpperOperator: "<=",
					UpperValue:    floatPtr(30.0),
				},
			},
			wantErr: false,
		},
		{
			name: "compound threshold missing lower value",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					LowerOperator: ">=",
				},
			},
			wantErr: true,
		},
		{
			name: "compound threshold missing upper operator",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:      "temperature",
					UpperValue: floatPtr(30.0),
				},
			},
			wantErr: true,
		},
		{
			name: "threshold with no simple or compound values",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field: "pm25",
				},
			},
			wantErr: true,
		},
		{
			name: "simple and compound threshold together should fail",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "pm25",
					Operator:      ">",
					Value:         floatPtr(35.0),
					LowerOperator: ">=",
					LowerValue:    floatPtr(10.0),
				},
			},
			wantErr: true,
		},
		{
			name: "invalid lower operator",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					LowerOperator: "!=",
					LowerValue:    floatPtr(10.0),
				},
			},
			wantErr: true,
		},
		{
			name: "invalid upper operator",
			req: structs.WebhookRegistration{
				URL:     "https://example.com/webhook",
				Country: "NO",
				Event:   constants.EventThreshold,
				Threshold: &structs.Threshold{
					Field:         "temperature",
					UpperOperator: "!=",
					UpperValue:    floatPtr(30.0),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNotification(tt.req)
			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestBuildThresholdDetails(t *testing.T) {
	t.Run("nil threshold returns nil", func(t *testing.T) {
		got := buildThresholdDetails(nil, 42.0)
		if got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
	})

	t.Run("simple threshold", func(t *testing.T) {
		threshold := &structs.Threshold{
			Field:    "pm25",
			Operator: ">",
			Value:    floatPtr(35.0),
		}

		got := buildThresholdDetails(threshold, 47.3)
		if got == nil {
			t.Fatal("expected details, got nil")
		}
		if got.Field != "pm25" {
			t.Fatalf("got field %q, want pm25", got.Field)
		}
		if got.MeasuredValue != 47.3 {
			t.Fatalf("got measuredValue %v, want 47.3", got.MeasuredValue)
		}
		if got.Operator != ">" {
			t.Fatalf("got operator %q, want >", got.Operator)
		}
		if got.Threshold == nil || *got.Threshold != 35.0 {
			t.Fatalf("got threshold %+v, want 35.0", got.Threshold)
		}
	})

	t.Run("compound threshold", func(t *testing.T) {
		threshold := &structs.Threshold{
			Field:         "temperature",
			LowerOperator: ">=",
			LowerValue:    floatPtr(10.0),
			UpperOperator: "<=",
			UpperValue:    floatPtr(30.0),
		}

		got := buildThresholdDetails(threshold, 22.5)
		if got == nil {
			t.Fatal("expected details, got nil")
		}
		if got.Field != "temperature" {
			t.Fatalf("got field %q, want temperature", got.Field)
		}
		if got.MeasuredValue != 22.5 {
			t.Fatalf("got measuredValue %v, want 22.5", got.MeasuredValue)
		}
		if got.LowerOperator != ">=" {
			t.Fatalf("got lowerOperator %q, want >=", got.LowerOperator)
		}
		if got.LowerValue == nil || *got.LowerValue != 10.0 {
			t.Fatalf("got lowerValue %+v, want 10.0", got.LowerValue)
		}
		if got.UpperOperator != "<=" {
			t.Fatalf("got upperOperator %q, want <=", got.UpperOperator)
		}
		if got.UpperValue == nil || *got.UpperValue != 30.0 {
			t.Fatalf("got upperValue %+v, want 30.0", got.UpperValue)
		}
	})
}
