package services

import (
	"assignment-2/internal/utility/structs"
	"testing"
)

func TestMatchesThreshold(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		threshold float64
		value     float64
		want      bool
	}{
		{"greater true", ">", 10, 20, true},
		{"greater false", ">", 20, 10, false},
		{"greater equal true", ">=", 10, 10, true},
		{"less true", "<", 20, 10, true},
		{"less equal true", "<=", 10, 10, true},
		{"invalid operator", "==", 10, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MatchesThreshold(tt.operator, tt.threshold, tt.value)
			if got != tt.want {
				t.Errorf("Got %v, want %v", got, tt.want)
			}
		})
	}
}
func TestMatchesCompoundThreshold(t *testing.T) {
	single := 35.0
	lower := 5.0
	upper := 20.0

	tests := []struct {
		name  string
		th    *structs.Threshold
		value float64
		want  bool
	}{
		{
			name: "simple threshold true",
			th: &structs.Threshold{
				Field:    "pm25",
				Operator: ">=",
				Value:    &single,
			},
			value: 40,
			want:  true,
		},
		{
			name: "simple threshold false",
			th: &structs.Threshold{
				Field:    "pm25",
				Operator: ">=",
				Value:    &single,
			},
			value: 20,
			want:  false,
		},
		{
			name: "compound threshold true",
			th: &structs.Threshold{
				Field:         "temperature",
				LowerOperator: ">=",
				LowerValue:    &lower,
				UpperOperator: "<=",
				UpperValue:    &upper,
			},
			value: 12,
			want:  true,
		},
		{
			name: "compound threshold false above upper",
			th: &structs.Threshold{
				Field:         "temperature",
				LowerOperator: ">=",
				LowerValue:    &lower,
				UpperOperator: "<=",
				UpperValue:    &upper,
			},
			value: 25,
			want:  false,
		},
		{
			name:  "nil threshold",
			th:    nil,
			value: 10,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MatchesCompoundThreshold(tt.th, tt.value)
			if got != tt.want {
				t.Errorf("Got %v, want %v", got, tt.want)
			}
		})
	}
}
