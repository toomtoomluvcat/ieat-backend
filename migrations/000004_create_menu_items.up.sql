CREATE TABLE menu_items(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    price decimal(6,2) NOT NULL,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id),
    categories_id BIGINT,
    FOREIGN KEY(categories_id,restaurant_id)
        REFERENCES categories(id,restaurant_id)
        ON DELETE SET NULL (categories_id)
);
