-- enable uuid
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE reward_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    user_id UUID NOT NULL,
    stock_symbol VARCHAR(20) NOT NULL,

    quantity NUMERIC(18,6) NOT NULL CHECK (quantity > 0),

    rewarded_at TIMESTAMP NOT NULL,
    idempotency_key VARCHAR(64) UNIQUE,

    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_reward_events_user_time
    ON reward_events (user_id, rewarded_at);


CREATE TABLE portfolio_holdings (
    user_id UUID NOT NULL,
    stock_symbol VARCHAR(20) NOT NULL,

    quantity NUMERIC(18,6) NOT NULL CHECK (quantity >= 0),

    PRIMARY KEY (user_id, stock_symbol)
);


CREATE TABLE stock_prices (
    stock_symbol VARCHAR(20) PRIMARY KEY,

    price_inr NUMERIC(18,4) NOT NULL CHECK (price_inr > 0),

    updated_at TIMESTAMP NOT NULL
);


CREATE TABLE company_costs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    reward_id UUID NOT NULL REFERENCES reward_events(id),

    stock_symbol VARCHAR(20) NOT NULL,
    quantity NUMERIC(18,6) NOT NULL,

    price_per_unit NUMERIC(18,4) NOT NULL,
    brokerage_fee NUMERIC(18,4) NOT NULL,
    tax NUMERIC(18,4) NOT NULL,

    total_cost NUMERIC(18,4) NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now()
);
