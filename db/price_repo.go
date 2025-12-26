package db

import (
	"context"
	"database/sql"
	"time"
)

func FetchStockPrice(
	ctx context.Context,
	tx *sql.Tx,
	symbol string,
) (float64, error) {

	var price float64

	// Try to read existing price
	err := tx.QueryRowContext(
		ctx,
		`SELECT price_inr FROM stock_prices WHERE stock_symbol = $1`,
		symbol,
	).Scan(&price)

	if err == nil {
		return price, nil
	}

	if err != sql.ErrNoRows {
		return 0, err
	}

	// Initialize price if not present
	price = 1000.0 // mocked initial price
	now := time.Now().UTC()

	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO stock_prices (stock_symbol, price_inr, updated_at)
		VALUES ($1, $2, $3)
		`,
		symbol,
		price,
		now,
	)

	if err != nil {
		return 0, err
	}

	return price, nil
}
