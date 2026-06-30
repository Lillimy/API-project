package structs

import "time"


/*
	CacheItem: represents a cached entry stored in Firestore.
	It contains the cached data along with an expiration timestamp.
*/

type CacheItem struct {
	Data    	map[string]interface{} 		`firestore:"data" json:"data"`
	ExpireAt 	time.Time					`firestore:"expireAt" json:"expireAt"`
}

