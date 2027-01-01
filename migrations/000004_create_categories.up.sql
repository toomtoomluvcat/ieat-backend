CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    name          VARCHAR(50) NOT NULL,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id)
);
CREATE INDEX idx_categories_deleted_at ON categories (deleted_at);
