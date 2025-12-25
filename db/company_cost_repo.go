package db

import (
	"context"
	"database/sql"
)

func InsertCompanyCost(
	ctx context.Context,
	tx *sql.Tx,
	rewardID, symbol string,
	quantity, price, brokerage, tax, total float64,
) error {

	query := `
		INSERT INTO company_costs
		(reward_id, stock_symbol, quantity, price_per_unit, brokerage_fee, tax, total_cost)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := tx.ExecContext(
		ctx, query,
		rewardID, symbol, quantity, price, brokerage, tax, total,
	)

	return err
}
