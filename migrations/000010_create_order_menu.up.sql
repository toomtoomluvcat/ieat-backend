CREATE TABLE order_menu (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    order_id BIGINT NOT NULL REFERENCES orders(id),
    menu_id  BIGINT NOT NULL REFERENCES menu(id)
);
CREATE INDEX idx_order_menu_deleted_at ON order_menu (deleted_at);
