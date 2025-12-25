package models

import "time"

type CompanyCost struct {
	ID           string
	RewardID     string
	StockSymbol  string
	Quantity     float64
	PricePerUnit float64
	BrokerageFee float64
	Tax          float64
	TotalCost    float64
	CreatedAt    time.Time
}
