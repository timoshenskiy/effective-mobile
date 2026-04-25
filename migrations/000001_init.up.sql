CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS subscriptions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name TEXT NOT NULL CHECK (length(btrim(service_name)) > 0),
    price        INTEGER NOT NULL CHECK (price >= 0),
    user_id      UUID NOT NULL,
    start_date   DATE NOT NULL,
    end_date     DATE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT subscriptions_period_chk CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT subscriptions_start_first_of_month CHECK (date_trunc('month', start_date) = start_date),
    CONSTRAINT subscriptions_end_first_of_month CHECK (end_date IS NULL OR date_trunc('month', end_date) = end_date)
);

CREATE INDEX IF NOT EXISTS subscriptions_user_id_idx ON subscriptions (user_id);
CREATE INDEX IF NOT EXISTS subscriptions_service_name_idx ON subscriptions (lower(service_name));
CREATE INDEX IF NOT EXISTS subscriptions_period_idx ON subscriptions (start_date, end_date);
