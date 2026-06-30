package services

import (
	"assignment-2/internal/utility/structs"
)

/*
Evaluates a single comparison operaoperator
*/
func MatchesThreshold(operator string, threshold, value float64) bool {
	switch operator {
	case ">":
		return value > threshold
	case "<":
		return value < threshold
	case ">=":
		return value >= threshold
	case "<=":
		return value <= threshold
	default:
		return false
	}
}

/*
Evaluates full threshold configuration
*/
func MatchesCompoundThreshold(t *structs.Threshold, value float64) bool {
	if t == nil {
		return false
	}

	// Simple threshold
	if t.Operator != "" && t.Value != nil {
		return MatchesThreshold(t.Operator, *t.Value, value)
	}

	hasBound := false

	// Compound threshold
	if t.LowerOperator != "" && t.LowerValue != nil {
		hasBound = true
		if !MatchesThreshold(t.LowerOperator, *t.LowerValue, value) {
			return false
		}
	}

	if t.UpperOperator != "" && t.UpperValue != nil {
		hasBound = true
		if !MatchesThreshold(t.UpperOperator, *t.UpperValue, value) {
			return false
		}
	}

	return hasBound

}
