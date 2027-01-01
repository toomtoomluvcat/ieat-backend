-- If rows exist, ADD COLUMN ... NOT NULL fails and nothing is deleted
BEGIN;
ALTER TABLE images ADD COLUMN order_id BIGINT NOT NULL REFERENCES orders(id);
ALTER TABLE images DROP COLUMN menu_id;
ALTER INDEX idx_images_deleted_at RENAME TO idx_image_deleted_at;
ALTER TABLE images RENAME TO image;
COMMIT;
