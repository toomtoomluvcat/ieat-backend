-- เป็น NULL ได้ เพราะ user ที่เพิ่ง login ครั้งแรกยังไม่มีร้าน
ALTER TABLE users ADD COLUMN restaurant_id BIGINT REFERENCES restaurants(id);
CREATE INDEX idx_users_restaurant_id ON users (restaurant_id);

-- user เดิม: ใช้ร้านแรกที่เป็นสมาชิก
UPDATE users u
SET restaurant_id = (
    SELECT rm.restaurants_id
    FROM restaurants_member rm
    WHERE rm.users_id = u.id AND rm.deleted_at IS NULL
    ORDER BY rm.id
    LIMIT 1
);
