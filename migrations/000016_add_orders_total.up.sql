-- ราคารวมของออเดอร์ ณ เวลาที่สั่ง = ราคาเมนูทุกรายการ + extra_price ของตัวเลือกที่เพิ่ม
ALTER TABLE orders ADD COLUMN total DECIMAL(10,2) NOT NULL DEFAULT 0 CHECK (total >= 0);

-- ออเดอร์เดิม: คำนวณจากราคาปัจจุบัน
-- รวมราคาตัวเลือกใน subquery แยก เพื่อไม่ให้ราคาเมนูถูกนับซ้ำเมื่อมีหลายตัวเลือก
UPDATE orders o
SET total = COALESCE((
    SELECT SUM(m.price + COALESCE((
        SELECT SUM(c.extra_price)
        FROM order_options oo
        JOIN choices c ON c.id = oo.choice_id
        WHERE oo.order_item_id = om.id AND oo.deleted_at IS NULL
    ), 0))
    FROM order_menus om
    JOIN menus m ON m.id = om.menu_id
    WHERE om.order_id = o.id AND om.deleted_at IS NULL
), 0);
