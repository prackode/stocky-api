package models

import "time"

type StockPrice struct {
	StockSymbol string
	PriceINR    float64
	UpdatedAt   time.Time
}
