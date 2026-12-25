CREATE TABLE categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(40) NOT NULL,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    UNIQUE (id, restaurant_id)
);
