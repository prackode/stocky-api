# Stocky `backend`
A backend service that rewards users with shares of Indian stocks (e.g. RELIANCE, TCS) and tracks both **user portfolios** and **internal company costs**.  
Stock prices are updated periodically using a background worker, and APIs expose reward history and portfolio valuation.


## Features

- Reward users with stock shares (idempotent, transactional)
- Track user portfolio holdings
- Track internal company costs (price, brokerage, tax)
- Periodically update stock prices (mocked)
- Compute:
  - Today’s rewards
  - Historical INR value (until T-1)
  - Current portfolio valuation


## Tech stack

- **Golang**
- [**Gin**](https://github.com/gin-gonic/gin) – HTTP framework
- [**Logrus**](https://github.com/sirupsen/logrus) – logging
- **PostgreSQL** – persistence

## DB schema

- `reward_events` – immutable record of rewards given
- `portfolio_holdings` – current holdings per user
- `stock_prices` – latest known price per stock
- `company_costs` – internal cost tracking per reward


## How to run

### 1. Create database

```bash
create database assignment
```
Apply migrations:
```
psql -U postgres -d assignment -f db/migrations/001_init_schema.sql
```

### 2. Configure environment

Create a .env file:
```
APP_ENV=local
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=assignment
```

### 3. Run the Server

```
go run server/main.go
```

#### The API server will:

- spin the backend service
- launch a background price updater

## Background price worker

- Runs as a background goroutine inside the API server
- Periodically updates prices in stock_prices
- Isolated from request handling (panic-safe, non-blocking)

## API endpoints
`POST /reward`

Reward a user with shares of a stock.
```
{
  "user_id": "uuid",
  "stock_symbol": "RELIANCE",
  "quantity": 2
}
```

Supports idempotency via the `Idempotency-Key` header.

`GET /today-stocks/{userId}`

Returns today’s rewards grouped by stock.

`GET /historical-inr/{userId}`

Returns INR value of rewards for all past days (up to yesterday).

`GET /stats/{userId}`

Returns:
- Today’s rewards (grouped)
- Current portfolio INR value

`GET /portfolio/{userId}`

Returns per-stock holdings with current INR value.

## Design notes
- Idempotency prevents duplicate rewards during retries.
- Company costs are tracked separately for internal accounting clarity.
- Pricing is centralized via `stock_prices` to avoid inconsistencies.
- Historical valuation and current valuation are intentionally separated.

## Useful considerations

- **Duplicate requests**: handled using idempotency keys enforced at the database level.
- **Price update failures**: system continues using last known prices.
- **Adjustments / refunds**: can be modeled as compensating reward events.
- **Stock splits / mergers**: historical rewards remain immutable; adjustments would apply at the portfolio and pricing layer.
