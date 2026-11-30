# Security Notes (Study Version)

> โปรเจกต์นี้เป็นตัวอย่างเพื่อการศึกษา ใช้ in-memory storage และไม่มี auth เต็มรูปแบบ

## What is included
- **Input validation**: Gin binding + service/domain validation (รวม Thai ID checksum, policy business rules)
- **Mass assignment protection**: ใช้ DTO request/response แยกจาก domain entity
- **Error handling**: RFC7807-style ProblemDetails ผ่าน middleware; ไม่คืน stack trace ให้ client
- **Soft delete**: customer/policy ใช้ `DeletedAt` และ repo กรองข้อมูลที่ถูกลบ
- **Trace ID**: middleware ใส่ `X-Request-ID` / `traceId` ใน error response

## Not included / Production TODO
- Authentication/Authorization (JWT/RBAC)
- Persistent DB with constraints/transactions/migrations
- Rate limiting, CORS policy, security headers, TLS termination
- Secrets manager, audit logging, PII masking in logs
- CI/CD security scanning and dependency scanning
