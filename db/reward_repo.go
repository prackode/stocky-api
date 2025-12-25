package db

import (
	"context"
	"database/sql"
	"time"
)

func InsertRewardEvent(
	ctx context.Context,
	tx *sql.Tx,
	userID, symbol string,
	quantity float64,
	rewardedAt time.Time,
	idempotencyKey *string,
) (string, error) {

	var rewardID string

	query := `
		INSERT INTO reward_events
		(user_id, stock_symbol, quantity, rewarded_at, idempotency_key)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	err := tx.QueryRowContext(
		ctx, query,
		userID, symbol, quantity, rewardedAt, idempotencyKey,
	).Scan(&rewardID)

	return rewardID, err
}
