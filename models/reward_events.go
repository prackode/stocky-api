package models

import "time"

type RewardEvent struct {
	ID             string
	UserID         string
	StockSymbol    string
	Quantity       float64
	RewardedAt     time.Time
	IdempotencyKey *string
	CreatedAt      time.Time
}
