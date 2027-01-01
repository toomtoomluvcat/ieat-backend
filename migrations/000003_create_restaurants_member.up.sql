CREATE TABLE restaurants_member (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    users_id       BIGINT NOT NULL REFERENCES users(id),
    restaurants_id BIGINT NOT NULL REFERENCES restaurants(id),
    UNIQUE (users_id, restaurants_id)
);
CREATE INDEX idx_restaurants_member_deleted_at ON restaurants_member (deleted_at);
