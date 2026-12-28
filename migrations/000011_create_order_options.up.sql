CREATE TABLE order_options (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    choice_id     UUID NOT NULL REFERENCES choices(id),
    order_item_id UUID NOT NULL REFERENCES order_menu(id)
);
