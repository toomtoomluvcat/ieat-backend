CREATE TABLE choices (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(100) NOT NULL,
    extra_price DECIMAL(8,2) NOT NULL DEFAULT 0,
    option_id   UUID NOT NULL REFERENCES options(id)
);
