package db

import "database/sql"

type HoldingView struct {
	Symbol   string
	Quantity float64
	Price    float64
}

func GetPortfolio(dbConn *sql.DB, userID string) ([]HoldingView, error) {
	rows, err := dbConn.Query(`
		SELECT h.stock_symbol, h.quantity, p.price_inr
		FROM portfolio_holdings h
		JOIN stock_prices p ON p.stock_symbol = h.stock_symbol
		WHERE h.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []HoldingView
	for rows.Next() {
		var h HoldingView
		if err := rows.Scan(&h.Symbol, &h.Quantity, &h.Price); err != nil {
			return nil, err
		}
		res = append(res, h)
	}

	return res, nil
}

func GetTodayRewards(dbConn *sql.DB, userID string) (map[string]float64, error) {
	rows, err := dbConn.Query(`
		SELECT stock_symbol, SUM(quantity)
		FROM reward_events
		WHERE user_id = $1
		  AND rewarded_at::date = CURRENT_DATE
		GROUP BY stock_symbol
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)
	for rows.Next() {
		var symbol string
		var qty float64
		rows.Scan(&symbol, &qty)
		result[symbol] = qty
	}

	return result, nil
}

func GetHistoricalINR(dbConn *sql.DB, userID string) (map[string]float64, error) {
	rows, err := dbConn.Query(`
		SELECT DATE(r.rewarded_at), SUM(c.total_cost)
		FROM company_costs c
		JOIN reward_events r ON r.id = c.reward_id
		WHERE r.user_id = $1
		  AND r.rewarded_at::date < CURRENT_DATE
		GROUP BY DATE(r.rewarded_at)
		ORDER BY DATE(r.rewarded_at)
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)
	for rows.Next() {
		var date string
		var total float64
		rows.Scan(&date, &total)
		result[date] = total
	}

	return result, nil
}

func GetTodayStocks(dbConn *sql.DB, userID string) (map[string]float64, error) {
	rows, err := dbConn.Query(`
		SELECT stock_symbol, SUM(quantity)
		FROM reward_events
		WHERE user_id = $1
		  AND rewarded_at::date = CURRENT_DATE
		GROUP BY stock_symbol
		`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)
	for rows.Next() {
		var symbol string
		var qty float64
		rows.Scan(&symbol, &qty)
		result[symbol] = qty
	}

	return result, nil
}
