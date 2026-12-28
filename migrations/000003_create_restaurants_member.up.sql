CREATE TABLE restaurants_member (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    users_id       UUID NOT NULL REFERENCES users(id),
    restaurants_id UUID NOT NULL REFERENCES restaurants(id),
    UNIQUE (users_id, restaurants_id)
);
