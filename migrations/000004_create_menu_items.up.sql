CREATE TABLE menu_items(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    price decimal(6,2) NOT NULL,
    restaurant_id BIGINT NOT NULL REFERENCES restaurant(id),
    categories_id BIGINT,
    FOREIGN KEY(restaurant_id,categories_id)
        REFERENCES categories(restaurant_id,id)
        ON DELETE SET NULL (categories)  
);
