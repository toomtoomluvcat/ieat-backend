-- Images belong to a menu, not an order
-- order_id cannot be converted to menu_id. If rows exist, ADD COLUMN ... NOT NULL fails and nothing is deleted
BEGIN;
ALTER TABLE image RENAME TO images;
ALTER INDEX idx_image_deleted_at RENAME TO idx_images_deleted_at;
ALTER TABLE images ADD COLUMN menu_id BIGINT NOT NULL REFERENCES menus(id);
ALTER TABLE images DROP COLUMN order_id;
CREATE INDEX idx_images_menu_id ON images (menu_id);
COMMIT;
