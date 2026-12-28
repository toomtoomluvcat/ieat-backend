CREATE TABLE images (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image_url VARCHAR(100) NOT NULL,
    order_id  UUID NOT NULL REFERENCES orders(id)
);
