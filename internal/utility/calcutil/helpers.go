package calcutil

import (
	"math"
	"time"
)

/*
RoundTo rounds a float to the specified number of decimal places

Returns the original value if places is negative
*/
func RoundTo(value float64, places int) float64 {
	if places < 0 {
		return value
	}

	factor := math.Pow(10, float64(places))
	return math.Round(value*factor) / factor
}

/*
NowFormatted returns the current time in YYYYMMDD HH:MM format
*/
func NowFormatted() string {
	return time.Now().Format("20060102 15:04")
}

/*
GetFloat retrieves a float64 value from a map

Returns false if the key is missing or not a float64
*/
func GetFloat(data map[string]interface{}, key string) (float64, bool) {
	val, ok := data[key]
	if !ok {
		return 0, false
	}

	f, ok := val.(float64)
	return f, ok
}

/*
GetString retrieves a string value from a map

Returns false if the key is missing or not a string
*/
func GetString(data map[string]interface{}, key string) (string, bool) {
	val, ok := data[key]
	if !ok {
		return "", false
	}

	s, ok := val.(string)
	return s, ok
}
