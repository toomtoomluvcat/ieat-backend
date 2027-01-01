CREATE TABLE options (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    title           VARCHAR(100) NOT NULL,
    is_multi_choice BOOLEAN NOT NULL DEFAULT FALSE,
    is_require      BOOLEAN NOT NULL DEFAULT FALSE,
    menu_id         BIGINT NOT NULL REFERENCES menu(id)
);
CREATE INDEX idx_options_deleted_at ON options (deleted_at);
