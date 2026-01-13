CREATE SCHEMA IF NOT EXISTS wb;

CREATE TABLE IF NOT EXISTS wb.transactions
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type        VARCHAR(10)    NOT NULL CHECK (type IN ('income', 'expense')),
    amount      NUMERIC(12, 2) NOT NULL CHECK (amount > 0),
    date        DATE           NOT NULL,
    category    VARCHAR(255)   NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ      DEFAULT now(),
    updated_at  TIMESTAMPTZ      DEFAULT now()
);

CREATE INDEX idx_transactions_date ON wb.transactions(date);
CREATE INDEX idx_transactions_type ON wb.transactions(type);
CREATE INDEX idx_transactions_category ON wb.transactions(category);

