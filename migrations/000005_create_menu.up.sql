CREATE TABLE menu (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    name          VARCHAR(150) NOT NULL,
    price         DECIMAL(8,2) NOT NULL,
    categories_id BIGINT REFERENCES categories(id) ON DELETE SET NULL
);
CREATE INDEX idx_menu_deleted_at ON menu (deleted_at);
