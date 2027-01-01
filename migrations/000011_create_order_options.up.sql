CREATE TABLE order_options (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    choice_id     BIGINT NOT NULL REFERENCES choices(id),
    order_item_id BIGINT NOT NULL REFERENCES order_menu(id)
);
CREATE INDEX idx_order_options_deleted_at ON order_options (deleted_at);
