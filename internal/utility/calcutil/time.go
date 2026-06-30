package timeutil

import "time"

func NowFormatted() string {
	return time.Now().Format("20060102 15:04")
}
