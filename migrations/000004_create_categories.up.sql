CREATE TABLE categories (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(50) NOT NULL,
    restaurant_id UUID NOT NULL REFERENCES restaurants(id)
);
