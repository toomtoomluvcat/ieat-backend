CREATE TYPE option_selection_type AS ENUM ('single', 'multiple');
CREATE TYPE payment_method        AS ENUM ('cash', 'card', 'transfer', 'qr', 'other');

CREATE TABLE users (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email     TEXT NOT NULL UNIQUE,
    username  TEXT NOT NULL
);

CREATE TABLE restaurants (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE RESTRICT,
    name         TEXT   NOT NULL,
    admin_name   TEXT   NOT NULL,
    founded_on   DATE,
    description  TEXT
);

CREATE TABLE images (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    uploaded_by  BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    url          TEXT   NOT NULL
);
CREATE INDEX idx_images_uploaded_by ON images (uploaded_by);

CREATE TABLE categories (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    restaurant_id  BIGINT  NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name           TEXT    NOT NULL,
    UNIQUE (restaurant_id, name),
    UNIQUE (id, restaurant_id)
);

CREATE TABLE menu_items (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    restaurant_id     BIGINT        NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    category_id       BIGINT        NOT NULL,
    image_id          BIGINT        REFERENCES images(id) ON DELETE SET NULL,
    name              TEXT          NOT NULL,
    short_description VARCHAR(255),
    price             NUMERIC(10,2) NOT NULL CHECK (price >= 0),
    is_available      BOOLEAN       NOT NULL DEFAULT true,
    is_active         BOOLEAN       NOT NULL DEFAULT true,

    CONSTRAINT fk_menu_category FOREIGN KEY (category_id, restaurant_id)
        REFERENCES categories (id, restaurant_id) ON DELETE RESTRICT
);
CREATE INDEX idx_menu_items_restaurant_category ON menu_items (restaurant_id, category_id);

CREATE TABLE option_groups (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    restaurant_id   BIGINT                NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name            TEXT                  NOT NULL,
    selection_type  option_selection_type NOT NULL,
    is_required     BOOLEAN               NOT NULL DEFAULT false,
    max_select      INT,
    note            TEXT,
    is_active       BOOLEAN               NOT NULL DEFAULT true,
    UNIQUE (id, restaurant_id),
    CONSTRAINT chk_group_select CHECK (
        (selection_type = 'single'   AND max_select = 1)
     OR (selection_type = 'multiple' AND (max_select IS NULL OR max_select >= 1))
    )
);

CREATE TABLE option_choices (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    group_id      BIGINT        NOT NULL REFERENCES option_groups(id) ON DELETE CASCADE,
    name          TEXT          NOT NULL,
    price_delta   NUMERIC(10,2) NOT NULL DEFAULT 0,
    is_required   BOOLEAN       NOT NULL DEFAULT false,
    note          TEXT,
    is_available  BOOLEAN       NOT NULL DEFAULT true,
    UNIQUE (group_id, name)
);

CREATE TABLE menu_item_option_groups (
    menu_item_id     BIGINT NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    option_group_id  BIGINT NOT NULL REFERENCES option_groups(id) ON DELETE RESTRICT,
    PRIMARY KEY (menu_item_id, option_group_id)
);

CREATE TABLE orders (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    restaurant_id   BIGINT         NOT NULL REFERENCES restaurants(id) ON DELETE RESTRICT,
    created_by      BIGINT         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    business_date   DATE           NOT NULL,
    total           NUMERIC(12,2)  NOT NULL DEFAULT 0 CHECK (total >= 0),
    payment_method  payment_method,
    note            TEXT
);
CREATE INDEX idx_orders_restaurant_date ON orders (restaurant_id, business_date);

CREATE TABLE order_items (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id              BIGINT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_item_id          BIGINT        REFERENCES menu_items(id) ON DELETE SET NULL,
    item_name_snapshot    TEXT          NOT NULL,
    base_price_snapshot   NUMERIC(10,2) NOT NULL CHECK (base_price_snapshot >= 0),
    options_total         NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (options_total >= 0),
    quantity              INT           NOT NULL CHECK (quantity > 0),
    line_total            NUMERIC(12,2) GENERATED ALWAYS AS ((base_price_snapshot + options_total) * quantity) STORED,
    note                  TEXT
);
CREATE INDEX idx_order_items_order ON order_items (order_id);

CREATE TABLE order_item_options (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_item_id         BIGINT        NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
    choice_id             BIGINT        REFERENCES option_choices(id) ON DELETE SET NULL,
    group_name_snapshot   TEXT          NOT NULL,
    choice_name_snapshot  TEXT          NOT NULL,
    price_delta_snapshot  NUMERIC(10,2) NOT NULL DEFAULT 0
);
CREATE INDEX idx_order_item_options_item ON order_item_options (order_item_id);

CREATE VIEW daily_sales AS
SELECT
    restaurant_id,
    business_date          AS sale_date,
    COUNT(*)               AS orders_count,
    SUM(total)             AS revenue
FROM orders
GROUP BY restaurant_id, business_date;

CREATE VIEW monthly_sales AS
SELECT
    restaurant_id,
    date_trunc('month', business_date)::date  AS sale_month,
    COUNT(*)                                  AS orders_count,
    SUM(total)                                AS revenue
FROM orders
GROUP BY restaurant_id, date_trunc('month', business_date);
