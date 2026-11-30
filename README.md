# LoTToDo-GoFiber

REST API สำหรับระบบจัดการงานและรายการสิ่งที่ต้องทำ พัฒนาด้วย **Go, Fiber และ GORM (PostgreSQL)** โดยออกแบบตาม **Hexagonal Architecture (Ports & Adapters)** ร่วมกับ **Clean Architecture** เพื่อแยก domain, use case และ infrastructure อย่างชัดเจน

## สถานะโปรเจกต์

- REST API สำหรับจัดการผู้ใช้ (สมัครสมาชิก, ดูรายการ, ดูตาม ID) เชื่อมต่อ PostgreSQL
- Response และ error ใช้รูปแบบ envelope เดียวกันทุก endpoint พร้อม validation แบบ field-level
- มี `TxManager` สำหรับ transaction ผ่าน port, graceful shutdown และ structured logging (`slog`)
- ออกแบบให้ขยาย feature เพิ่มเติมได้โดยไม่ผูกกับ framework หรือตัวรับส่งข้อมูลภายนอก
- อยู่ระหว่างพัฒนา authentication (JWT) และระบบจัดการงาน (Todo)

## สารบัญ

- [Tech Stack](#tech-stack)
- [สถาปัตยกรรม](#สถาปัตยกรรม)
- [โครงสร้างโปรเจค](#โครงสร้างโปรเจค)
- [เริ่มต้นใช้งาน](#เริ่มต้นใช้งาน)
- [Environment Variables](#environment-variables)
- [API Endpoints](#api-endpoints)
- [คำสั่งที่ใช้บ่อย](#คำสั่งที่ใช้บ่อย)
- [วิธีเพิ่ม Feature ใหม่](#วิธีเพิ่ม-feature-ใหม่)
- [แนวทางการเขียน Test](#แนวทางการเขียน-test)
- [สิ่งที่ควรทำต่อ](#สิ่งที่ควรทำต่อ)

## Tech Stack

| ส่วน | เครื่องมือ |
|---|---|
| Language | Go 1.26+ |
| Web framework | [Fiber v2](https://github.com/gofiber/fiber) |
| ORM | [GORM](https://gorm.io) + PostgreSQL driver |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) |
| Logging | `log/slog` (JSON) |
| Config | godotenv + environment variables |
| Migration | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Container | Docker, Docker Compose |

> โค้ดใช้ `errors.AsType` ซึ่งมีตั้งแต่ Go 1.26

## สถาปัตยกรรม

หัวใจคือ **Dependency Rule**: dependency ต้องชี้เข้าหา domain เสมอ

```
        HTTP Request
             │
             ▼
┌──────────────────────────┐
│  adapter/inbound/http    │  Fiber handler, DTO, middleware
└────────────┬─────────────┘
             │ เรียกผ่าน port/input
             ▼
┌──────────────────────────┐
│  application/user        │  service.go (use case)
│   ├─ port/input.go       │
│   ├─ port/output.go ◄────┼──────────────┐
│   └─ port/tx.go     ◄────┼───────────┐  │
└────────────┬─────────────┘           │  │ implement
             │ ใช้                      │  │
             ▼                         │  │
┌──────────────────────────┐           │  │
│  domain/user             │           │  │
│  entity.go, errors.go    │           │  │
└──────────────────────────┘           │  │
                                       │  │
┌──────────────────────────────────────┴──┴──┐
│  adapter/outbound/persistence/gorm         │
│  userrepo (model, mapper, repository)      │
└────────────────────┬───────────────────────┘
                     ▼
              PostgreSQL
```

| Layer | หน้าที่ | พึ่งพาอะไรได้ |
|---|---|---|
| **Domain** | Entity, business rule, domain error | ไม่พึ่งใครเลย |
| **Application** | Use case และ Port (interface) | Domain |
| **Adapter (inbound)** | รับ request จากภายนอก เช่น HTTP | Application (port), Domain |
| **Adapter (outbound)** | ติดต่อ DB, external service | Application (port), Domain |
| **Bootstrap** | Composition root: สร้างและต่อ dependency ทุกชั้น | ทุกชั้น |
| **Platform** | config, database connection | ไลบรารีภายนอก |

**Port** คือ interface ที่ฝั่ง application เป็นเจ้าของ

- **Inbound port** (`port.UserService`) — handler เรียกใช้
- **Outbound port** (`port.UserRepository`, `port.TxManager`) — GORM adapter มา implement

**ข้อตกลงสำคัญ**

- GORM model (`UserModel`) แยกจาก domain entity (`User`) และแปลงผ่าน `mapper.go`
- Transaction ทำผ่าน `port/tx.go` ไม่ให้ `*gorm.DB` รั่วเข้า application
- ส่ง `context.Context` ผ่านทุกชั้น
- Wiring (dependency injection) ทำที่ `internal/bootstrap` ที่เดียว ส่วน `main.go` มีหน้าที่แค่โหลด config, เปิด DB และเริ่ม/หยุดเซิร์ฟเวอร์

### การจัดการ Error

Domain error ไม่รู้จัก HTTP การแปลงเป็น status code ทำที่ชั้น inbound adapter เท่านั้น:

- `httpx` เก็บของกลาง: `AppError`, `ErrorMapper`, `ValidationError`, response envelope
- แต่ละ module (เช่น `userhttp`) มี `MapError` ของตัวเอง แปลง domain error → `AppError`
- handler ของ module ที่มี error เฉพาะ implement `ErrorMapper()` เพื่อให้ `server.go` ลงทะเบียน mapper ให้อัตโนมัติ
- `middleware.NewErrorHandler` เป็น `fiber.ErrorHandler` กลาง: ลองแปลง validation error → `AppError` → mapper ของ module → `fiber.Error` ตามลำดับ ถ้าไม่รู้จักจะ log error จริงและตอบ `500 INTERNAL`

เมื่อเพิ่ม module ใหม่จึง **ไม่ต้องแก้** `httpx`, `server.go` หรือ `error_handler.go`

### ลำดับการไหลของ Request

```
routes.go -> middleware (auth) -> handler.go
  handler: httpx.BindAndValidate (parse -> Normalize -> validate)
        -> เรียก port/input (use case)
        -> สำเร็จ: map เป็น response DTO -> httpx.OK / Created
        -> ผิดพลาด: return err -> middleware/error_handler.go
```

## โครงสร้างโปรเจค

```
LoTToDo-GoFiber/
├── cmd/
│   └── api/
│       └── main.go                       # โหลด config, เปิด DB, graceful shutdown
├── internal/
│   ├── domain/
│   │   └── user/                         # entity.go, errors.go
│   ├── application/
│   │   └── user/
│   │       ├── port/                     # input.go, output.go, tx.go
│   │       └── service.go                # use case
│   ├── adapter/
│   │   ├── inbound/
│   │   │   └── http/
│   │   │       ├── server.go             # สร้าง Fiber app, middleware, register routes
│   │   │       ├── httpx/                # ของกลาง: errors, response, validator
│   │   │       ├── middleware/           # auth.go, error_handler.go
│   │   │       └── userhttp/             # handler, request, response, routes, errors
│   │   └── outbound/
│   │       ├── persistence/gorm/
│   │       │   ├── gormx/                # helper ของ GORM เช่น TxManager
│   │       │   └── userrepo/             # model, mapper, repository
│   │       └── external/                 # external services (ยังไม่มี)
│   ├── bootstrap/                        # app.go, repositories.go, service.go (DI)
│   └── platform/
│       ├── config/                       # อ่าน configuration
│       └── database/                     # เชื่อมต่อ PostgreSQL
├── migrations/                           # SQL migration files
├── pkg/                                  # utility ที่ reuse ได้จริง ๆ
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## เริ่มต้นใช้งาน

### สิ่งที่ต้องมี

- Go 1.26 ขึ้นไป
- Docker และ Docker Compose
- [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (ถ้าจะใช้ `make migrate-up`)

### ขั้นตอน

```bash
# 1. สร้างไฟล์ env
cp .env.example .env

# 2. เปิด PostgreSQL
make up

# 3. ติดตั้ง dependency (สร้าง go.sum)
make tidy

# 4. สร้างตาราง
make migrate-up

# 5. รันเซิร์ฟเวอร์
make run
```

เซิร์ฟเวอร์จะรันที่ `http://localhost:8080` และหยุดอย่างปลอดภัยเมื่อได้รับ `SIGINT` / `SIGTERM` (รอ request ที่ค้างอยู่สูงสุด 10 วินาที แล้วปิด connection ของ DB)

ตรวจสอบสถานะ:

```bash
curl localhost:8080/healthz
# {"status":"ok"}
```

## Environment Variables

| ตัวแปร | ค่าเริ่มต้น | คำอธิบาย |
|---|---|---|
| `APP_PORT` | `8080` | พอร์ตของ API |
| `DB_HOST` | `localhost` | host ของ PostgreSQL |
| `DB_PORT` | `5432` | พอร์ตของ PostgreSQL |
| `DB_USER` | `myuser` | ผู้ใช้ฐานข้อมูล |
| `DB_PASSWORD` | `mypassword` | รหัสผ่านฐานข้อมูล |
| `DB_NAME` | `mydatabase` | ชื่อฐานข้อมูล |
| `DB_SSLMODE` | `disable` | โหมด SSL |

## API Endpoints

Base path: `/api/v1`

| Method | Path | Auth | คำอธิบาย |
|---|---|---|---|
| GET | `/healthz` | - | health check |
| POST | `/api/v1/users` | public | สมัครสมาชิก |
| GET | `/api/v1/users` | ต้อง login | ดูรายการผู้ใช้ทั้งหมด |
| GET | `/api/v1/users/:id` | ต้อง login | ดูข้อมูลผู้ใช้ตาม ID |

> ตอนนี้ `middleware/auth.go` ยังเป็น placeholder จนกว่าจะทำ JWT เสร็จ

### รูปแบบ Response

ทุก endpoint ใช้ envelope เดียวกัน

สำเร็จ:

```json
{
  "success": true,
  "data": { },
  "meta": { "page": 1, "per_page": 20, "total": 100, "total_pages": 5 }
}
```

- `data` จะอยู่ใน response เสมอ (list ว่างจะได้ `[]`)
- `meta` ปรากฏเฉพาะ endpoint ที่แบ่งหน้า

ผิดพลาด:

```json
{
  "success": false,
  "error": {
    "code": "EMAIL_TAKEN",
    "message": "email already in use",
    "details": { }
  }
}
```

- `details` ปรากฏเฉพาะเมื่อมีรายละเอียด เช่น validation error รายฟิลด์

### POST `/api/v1/users`

Request

```bash
curl -X POST localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Somchai",
    "email": "somchai@example.com",
    "password": "12345678"
  }'
```

Response `201 Created`

```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "Somchai",
    "email": "somchai@example.com",
    "created_at": "2026-11-24T10:00:00+07:00"
  }
}
```

Validation

| ฟิลด์ | กฎ |
|---|---|
| `name` | จำเป็น, ไม่เกิน 100 ตัวอักษร |
| `email` | จำเป็น, ต้องเป็นอีเมลที่ถูกต้อง |
| `password` | จำเป็น, 8–72 ตัวอักษร |

`name` และ `email` จะถูก trim (และ `email` แปลงเป็นตัวพิมพ์เล็ก) **ก่อน** validate

ตัวอย่าง `422 Unprocessable Entity`

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "validation failed",
    "details": {
      "email": "must be a valid email",
      "password": "must be at least 8 characters"
    }
  }
}
```

### GET `/api/v1/users`

```bash
curl localhost:8080/api/v1/users
```

```json
{
  "success": true,
  "data": [
    { "id": 1, "name": "Somchai", "email": "somchai@example.com", "created_at": "2026-11-24T10:00:00+07:00" }
  ]
}
```

### GET `/api/v1/users/:id`

```bash
curl localhost:8080/api/v1/users/1
```

### Error Codes

| HTTP Status | `error.code` | เหตุการณ์ |
|---|---|---|
| 400 | `HTTP_ERROR` | body ไม่ถูกต้อง หรือ `id` ไม่ถูกต้อง |
| 404 | `USER_NOT_FOUND` | ไม่พบผู้ใช้ (`ErrNotFound`) |
| 409 | `EMAIL_TAKEN` | อีเมลซ้ำ (`ErrEmailTaken`) |
| 422 | `VALIDATION_ERROR` | validation ไม่ผ่าน (ดู `details`) |
| 500 | `INTERNAL` | ข้อผิดพลาดภายในระบบ (error จริงถูก log ฝั่งเซิร์ฟเวอร์) |

## คำสั่งที่ใช้บ่อย

| คำสั่ง | ทำอะไร |
|---|---|
| `make run` | รันแอป |
| `make build` | build เป็น binary ที่ `bin/api` |
| `make test` | รัน test ทั้งหมด (พร้อม race detector และ coverage) |
| `make tidy` | `go mod tidy` |
| `make up` / `make down` | เปิด / ปิด Docker Compose |
| `make migrate-up` | รัน migration ขึ้น |
| `make migrate-down` | ย้อน migration 1 ขั้น |

### รันด้วย Docker

```bash
docker build -t myapp .
docker run --rm -p 8080:8080 --env-file .env myapp
```

> ถ้าแอปรันใน container และ Postgres รันอีก container ให้ตั้ง `DB_HOST` เป็นชื่อ service (เช่น `postgres`) แทน `localhost`

> ใน `Dockerfile` ควรใช้ `ENTRYPOINT` แบบ exec form (เช่น `ENTRYPOINT ["./app"]`) เพื่อให้ process ได้รับ `SIGTERM` โดยตรง graceful shutdown จึงทำงานได้

## วิธีเพิ่ม Feature ใหม่

ตัวอย่าง: เพิ่ม feature `todo` ให้ทำตามลำดับจากในออกนอก

1. **Domain** — สร้าง `internal/domain/todo/` (entity + errors)
2. **Port** — สร้าง `internal/application/todo/port/` นิยาม `TodoService` (input) และ `TodoRepository` (output)
3. **Use case** — เขียน `internal/application/todo/service.go`
4. **Outbound adapter** — เพิ่ม `todorepo/` (model, mapper, repository) ใน `adapter/outbound/persistence/gorm/`
5. **Inbound adapter** — สร้าง `adapter/inbound/http/todohttp/` ประกอบด้วย
   - `handler.go`, `request.go`, `response.go`
   - `errors.go` — `MapError` แปลง domain error ของ todo เป็น `httpx.AppError`
   - `routes.go` — implement `RegisterRoutes(r fiber.Router)`
   - เพิ่มเมธอด `ErrorMapper() httpx.ErrorMapper` ใน handler
   - request ที่ต้อง normalize ให้ implement `Normalize()`
6. **Migration** — สร้างไฟล์ SQL ใหม่ใน `migrations/`
7. **Wiring** — เพิ่มใน `bootstrap/repositories.go`, `bootstrap/service.go` และส่ง handler เข้า `httpadapter.NewApp(...)` ใน `bootstrap/app.go`

ไม่ต้องแก้ `httpx`, `server.go` หรือ `error_handler.go`

## แนวทางการเขียน Test

| ชั้น | วิธีทดสอบ |
|---|---|
| Domain | unit test ล้วน ๆ ไม่ต้อง mock |
| Application | unit test โดย mock `UserRepository` และ `TxManager` (เช่น `mockery`, `testify/mock`) |
| Outbound adapter | integration test กับ Postgres จริงผ่าน [testcontainers-go](https://golang.testcontainers.org/) |
| Inbound adapter | `app.Test(req)` ของ Fiber โดย mock `UserService` และตรวจ envelope / status code |
| `httpx` | unit test `BindAndValidate` (normalize ก่อน validate, ข้อความ error ต่อฟิลด์) |

## สิ่งที่ควรทำต่อ

- [ ] JWT authentication (แทน placeholder ใน `middleware/auth.go`)
- [x] `TxManager` สำหรับ transaction ข้าม repository
- [x] Graceful shutdown
- [x] Structured logging (`slog`)
- [ ] เพิ่ม domain `todo`
- [ ] Pagination ให้ `GET /users` (ใช้ `httpx.Paginated`)
- [ ] Validate config ตอนเริ่มระบบ (`config.Load()` คืน error)
- [ ] CI pipeline (lint, test, build)