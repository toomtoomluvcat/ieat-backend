CREATE TABLE choices (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    title       VARCHAR(100) NOT NULL,
    extra_price DECIMAL(8,2) NOT NULL DEFAULT 0,
    option_id   BIGINT NOT NULL REFERENCES options(id)
);
CREATE INDEX idx_choices_deleted_at ON choices (deleted_at);
