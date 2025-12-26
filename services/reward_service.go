package services

import (
	"context"
	"time"

	"stocky/db"
)

type RewardService struct{}

func (s *RewardService) RewardUser(
	ctx context.Context,
	userID, symbol string,
	quantity float64,
	idempotencyKey *string,
) error {

	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rewardID, err := db.InsertRewardEvent(
		ctx, tx,
		userID, symbol,
		quantity,
		time.Now().UTC(),
		idempotencyKey,
	)
	if err != nil {
		return err
	}

	pricePerUnit, err := db.FetchStockPrice(ctx, tx, symbol)
	if err != nil {
		return err
	}

	base := quantity * pricePerUnit
	brokerage := base * 0.002
	tax := base * 0.001
	totalCost := base + brokerage + tax

	if err := db.UpsertPortfolio(ctx, tx, userID, symbol, quantity); err != nil {
		return err
	}

	if err := db.InsertCompanyCost(
		ctx, tx,
		rewardID, symbol,
		quantity,
		pricePerUnit,
		brokerage,
		tax,
		totalCost,
	); err != nil {
		return err
	}

	return tx.Commit()
}
