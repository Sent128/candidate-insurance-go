# Decisions (Go Hexagonal Study Version)

## 1) Hexagonal (Ports & Adapters)
- **Decision:** จัดโครงสร้างเป็น `core/domain`, `core/port`, `core/service`, `adapter/in/http`, `adapter/out/persistence/memory`
- **Why:** แยก business core ออกจาก transport/infra ชัดเจน ทำให้เปลี่ยน DB/HTTP framework ได้ง่ายขึ้น
- **Trade-off:** โค้ดและไฟล์มากขึ้น; ในเวอร์ชันนี้ service ยังพึ่ง DTO ของ HTTP adapter อยู่บ้าง (trade-off เพื่อความง่าย)

## 2) In-memory outbound adapter
- **Decision:** ใช้ in-memory repository ก่อน
- **Why:** รันและศึกษา flow ได้ทันที
- **Trade-off:** ข้อมูลหายเมื่อ restart; production ควรมี DB adapter + transaction + unique constraints

## 3) ProblemDetails กลาง
- **Decision:** `domain.AppError` + error middleware -> RFC7807-like response
- **Why:** รูปแบบ error สม่ำเสมอ

## 4) Validation 2 ชั้น
- **Decision:** Gin binding สำหรับ shape validation, service/domain สำหรับ business rules
- **Why:** แยกความรับผิดชอบและป้องกันกฎรั่วหลุดที่ boundary เดียว

## 5) Swaggo
- **Decision:** ใช้ swaggo + gin-swagger
- **Why:** มี API contract ให้ทดลองได้เร็ว; ต้อง regenerate เมื่อแก้ annotation
