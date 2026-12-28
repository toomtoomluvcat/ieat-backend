CREATE TABLE options (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(100) NOT NULL,
    is_multi_choice BOOLEAN NOT NULL DEFAULT FALSE,
    is_require      BOOLEAN NOT NULL DEFAULT FALSE,
    menu_id         UUID NOT NULL REFERENCES menu(id)
);
