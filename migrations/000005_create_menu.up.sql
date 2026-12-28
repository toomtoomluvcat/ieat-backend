CREATE TABLE menu (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(150) NOT NULL,
    price         DECIMAL(8,2) NOT NULL,
    categories_id UUID REFERENCES categories(id) ON DELETE SET NULL
);
