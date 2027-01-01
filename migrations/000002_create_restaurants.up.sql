CREATE TABLE restaurants (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    name       VARCHAR(50) NOT NULL
);
CREATE INDEX idx_restaurants_deleted_at ON restaurants (deleted_at);
