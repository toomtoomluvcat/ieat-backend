CREATE TABLE orders (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    table_id      SMALLINT NOT NULL
);
CREATE INDEX idx_orders_deleted_at ON orders (deleted_at);
