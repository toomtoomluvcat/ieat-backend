# ieat-backend

Backend สำหรับแอปพลิเคชัน POS ที่แปลงรูปภาพเมนูเป็นออเดอร์

ล็อกอินด้วย Google เท่านั้น ใช้ GORM จัดการ `created_at` / `updated_at` จึงไม่ประกาศในฐานข้อมูล

## โครงสร้างฐานข้อมูล

ไฟล์ schema: [`db/schema.sql`](db/schema.sql) (PostgreSQL 15+)

| กลุ่ม | ตาราง | หมายเหตุ |
|---|---|---|
| ผู้ใช้/ร้าน | `users`, `restaurants` | users เก็บ email และ username, 1 account : 1 ร้าน (`restaurants.user_id` UNIQUE) |
| รูปภาพ | `images` | เก็บ URL และผู้อัพ (`uploaded_by`), เวลาอัพใช้ `created_at` ของ GORM |
| เมนู | `categories`, `menu_items` | หมวดหมู่กำหนดเองได้, เมนูมีชื่อ ราคา คำอธิบายสั้น และรูปภาพ |
| ตัวเลือก/ท็อปปิ้ง | `option_groups`, `option_choices`, `menu_item_option_groups` | กลุ่มเป็น radio (`single`) หรือ multi-select (`multiple`), กลุ่มและตัวเลือกมี `is_required` และ `note`, เมนูหนึ่งผูกได้หลายกลุ่ม |
| POS | `orders`, `order_items`, `order_item_options` | ทุกออเดอร์ถือว่าจ่ายแล้ว ไม่มีส่วนลด, เก็บ snapshot ชื่อและราคา ณ เวลาสั่ง |
| รายงาน | view `daily_sales`, `monthly_sales` | รวมยอด `orders.total` ตาม `business_date` |

### ความสัมพันธ์หลัก

```
users 1──1 restaurants 1──* categories 1──* menu_items *──* option_groups 1──* option_choices
  │                           │                 │   (menu_item_option_groups)
  │                           └──* orders ──1──* order_items 1──* order_item_options
  └──* images ──1──* menu_items (image_id)
```

## การใช้งาน

```bash
createdb ieat
psql -d ieat -f db/schema.sql
```

## หมายเหตุการออกแบบ

- **ยอดรายวัน/รายเดือน**: ใช้ `orders.business_date` ย้อนดูได้โดย query ช่วงวันที่ใน view
- **ราคาย้อนหลังไม่เปลี่ยน**: `order_items` และ `order_item_options` เก็บชื่อและราคา snapshot
- **`orders.total`**: แอปต้องคำนวณจาก `order_items.line_total` ในทรานแซกชันเดียวกับการบันทึกออเดอร์
- **`payment_method`**: ยังเป็นค่าที่ไม่บังคับ ถ้าไม่ต้องการเก็บวิธีชำระ ลบคอลัมน์และ enum ได้
- **`restaurants.admin_name`**: ยังคงไว้ตามข้อกำหนดเดิม หากต้องการใช้ `users.username` แทน ลบคอลัมน์นี้ได้
