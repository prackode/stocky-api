package workers

import (
	"context"
	"math/rand"
	"time"

	"stocky/db"

	log "github.com/sirupsen/logrus"
)

func StartPriceWorker(ctx context.Context) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Errorf("price worker panicked: %v", r)
			}
		}()

		log.Info("price worker started")

		// Run immediately once on startup
		runOnce(ctx)

		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Info("price worker stopping")
				return
			case <-ticker.C:
				runOnce(ctx)
			}
		}
	}()
}

func runOnce(ctx context.Context) {
	log.Info("price worker cycle started")

	rows, err := db.DB.QueryContext(ctx, `
		SELECT DISTINCT stock_symbol
		FROM portfolio_holdings
	`)
	if err != nil {
		log.WithError(err).Error("failed to fetch stock symbols")
		return
	}
	defer rows.Close()

	now := time.Now().UTC()
	updated := 0

	for rows.Next() {
		var symbol string
		if err := rows.Scan(&symbol); err != nil {
			log.WithError(err).Error("failed to scan symbol")
			continue
		}

		price := mockPrice(symbol)

		_, err := db.DB.ExecContext(
			ctx,
			`
			INSERT INTO stock_prices (stock_symbol, price_inr, updated_at)
			VALUES ($1, $2, $3)
			ON CONFLICT (stock_symbol)
			DO UPDATE SET
				price_inr = EXCLUDED.price_inr,
				updated_at = EXCLUDED.updated_at
			`,
			symbol,
			price,
			now,
		)
		if err != nil {
			log.WithFields(log.Fields{
				"symbol": symbol,
			}).WithError(err).Error("failed to update price")
			continue
		}

		updated++
	}

	log.WithField("symbols_updated", updated).
		Info("price worker cycle completed")
}

func mockPrice(symbol string) float64 {
	base := 500 + rand.Float64()*2000
	return float64(int(base*10000)) / 10000
}
