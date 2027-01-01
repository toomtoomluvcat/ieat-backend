CREATE TABLE users (
    id         BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    email      VARCHAR(50) NOT NULL UNIQUE
);
CREATE INDEX idx_users_deleted_at ON users (deleted_at);
