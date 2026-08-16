CREATE TABLE IF NOT EXISTS invoices (
    id           TEXT PRIMARY KEY,          -- ID retornado pela Stark Bank
    amount       BIGINT NOT NULL,           -- em centavos
    name         TEXT NOT NULL,
    tax_id       TEXT NOT NULL,
    status       TEXT NOT NULL,             -- created | paid | canceled | ...
    fee          BIGINT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);

CREATE TABLE IF NOT EXISTS transfers (
    id           TEXT PRIMARY KEY,          -- ID retornado pela Stark Bank
    invoice_id   TEXT NOT NULL UNIQUE       -- garante idempotência
                 REFERENCES invoices(id) ON DELETE RESTRICT,
    amount       BIGINT NOT NULL,           -- valor efetivamente transferido
    status       TEXT NOT NULL,
    external_id  TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS webhook_events (
    id             BIGSERIAL PRIMARY KEY,
    event_id       TEXT,
    subscription   TEXT,
    payload        JSONB NOT NULL,
    received_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed      BOOLEAN NOT NULL DEFAULT FALSE
);