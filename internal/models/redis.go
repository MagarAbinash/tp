package models

type CacheItem struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	Expiration int    `json:"expiration,omitempty"` // in seconds, 0 means no expiration
}
