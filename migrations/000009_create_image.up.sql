CREATE TABLE image (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    image_url VARCHAR(100) NOT NULL,
    order_id  BIGINT NOT NULL REFERENCES orders(id)
);
CREATE INDEX idx_image_deleted_at ON image (deleted_at);
