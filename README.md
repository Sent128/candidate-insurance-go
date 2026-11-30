# PolicyHub Go (Hexagonal Study Project)

ตัวอย่าง backend ใน Go สำหรับระบบ Customer/Policy CRUD จัดโครงแบบ Hexagonal (Ports & Adapters) เพื่อศึกษาโครงสร้าง, validation, RFC7807 ProblemDetails, Swaggo, และ hot reload

## Tech Stack

- Go 1.26+
- Gin
- go-playground/validator
- swaggo/swag + gin-swagger
- testify
- Air (hot reload)

## Hexagonal Structure

```text
cmd/api/main.go                                         # composition root / wiring
internal/
  core/
    domain/                                             # entities, business rules, domain errors
      customer.go
      policy.go
      errors.go
      clock.go
    port/                                               # outbound/inbound ports (interfaces)
      customer_repository.go
      policy_repository.go
    service/                                            # use cases / application services
      customer_service.go
      policy_service.go
  adapter/
    in/
      http/
        dto/                                            # HTTP request/response DTOs
        handler/                                        # inbound HTTP handlers
        middleware/                                     # error/ProblemDetails middleware
        response/                                       # ProblemDetails schema
        router/                                         # route wiring
    out/
      persistence/
        memory/                                         # outbound repository adapters (in-memory)
docs/                                                   # generated swagger files
```

Dependency direction: `adapter/in -> core/service -> core/port <- adapter/out`, และ `core/domain` อยู่ตรงกลาง

## Run

```bash
go mod tidy
go run ./cmd/api
```

Hot reload:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
air
```

API: `http://localhost:8080`  
Swagger UI: `http://localhost:8080/swagger/index.html`

## Docker

```bash
docker compose up --build
```

## Test

```bash
go test ./...
```

## Swagger / Swaggo

Regenerate เมื่อแก้ annotation:

```bash
/Users/sent128/go/bin/swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
```

## API Endpoints

### Customers
- `POST /api/v1/customers`
- `GET /api/v1/customers?page=&pageSize=&search=`
- `GET /api/v1/customers/{id}`
- `PUT /api/v1/customers/{id}`
- `DELETE /api/v1/customers/{id}` (soft delete, 204)

### Policies
- `POST /api/v1/policies`
- `GET /api/v1/policies?page=&pageSize=&search=&customerId=&productType=&status=`
- `GET /api/v1/policies/{id}`
- `PUT /api/v1/policies/{id}` (Draft only)
- `DELETE /api/v1/policies/{id}` (Draft only, 204)
- `POST /api/v1/policies/{id}/activate`
- `POST /api/v1/policies/{id}/cancel`

## Key Rules

- DTO แยกจาก domain entity
- Validation 2 ชั้น: Gin binding + service/domain validation
- Thai National ID checksum
- Policy: `premium > 0 && <= sumInsured`, `endDate > startDate`, coverage <= 1 ปี (`Life` <= 30 ปี), อายุ ณ `startDate` (`Travel` 1-80, อื่น ๆ 18-70)
- State: Update/Delete เฉพาะ `Draft`, Activate จาก `Draft`, Cancel จาก `Draft/Active` พร้อม reason
- Policy number: `POL-YYYYMMDD-XXXX` running ต่อวัน

## Env

ดู `.env.example`

- `PORT` (default 8080)
- `CORS_ALLOW_ORIGIN` (default `*`)

## Notes

- `core/service` ใช้ input/output types ของตัวเอง (ไม่ผูกกับ HTTP DTO โดยตรง) ส่วน handler ทำ mapping ระหว่าง DTO <-> service model
- มี middleware พื้นฐาน: CORS, security headers, ProblemDetails error handler
- Outbound adapter ตอนนี้เป็น in-memory เพื่อให้รันง่าย
- มีตัวอย่าง GitHub Actions CI (`.github/workflows/ci.yml`)
- ต่อยอด production: DB adapter + migration + transaction/unique constraints, auth/RBAC, observability, rate limit, secret management
