CREATE TABLE order_menu (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id),
    menu_id  UUID NOT NULL REFERENCES menu(id)
);
