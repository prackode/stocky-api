package db

import (
	"context"
	"database/sql"
)

func UpsertPortfolio(
	ctx context.Context,
	tx *sql.Tx,
	userID, symbol string,
	quantity float64,
) error {

	query := `
		INSERT INTO portfolio_holdings (user_id, stock_symbol, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, stock_symbol)
		DO UPDATE SET quantity = portfolio_holdings.quantity + EXCLUDED.quantity
	`

	_, err := tx.ExecContext(ctx, query, userID, symbol, quantity)
	return err
}
