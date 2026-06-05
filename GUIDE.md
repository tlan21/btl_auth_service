# Auth Service — Hướng Dẫn Cho Dev Mới

> Tài liệu này giúp bạn setup và chạy auth service từ đầu trên máy local.
> Đọc từng bước theo thứ tự — mỗi bước phụ thuộc vào bước trước.

---

## 0. Tổng Quan

Auth service xử lý toàn bộ luồng xác thực người dùng (đăng ký, OTP, đăng nhập, token, reset password).

| Thành phần | Vai trò |
|---|---|
| **Fiber v2** | HTTP framework |
| **PostgreSQL** | Lưu trữ users, sessions, admin users, RBAC |
| **Redis :6379** | Cache user, rate limit OTP, sign_key |
| **Redis :6380** | Token storage, refresh token rotation |
| **RabbitMQ** | Publish sự kiện thu hồi token |
| **JWT RS256** | Access token + Refresh token (asymmetric) |

Service chạy mặc định tại `http://localhost:8080`.

---

## 1. Yêu Cầu Hệ Thống

Cài đặt các tool sau trước khi bắt đầu:

| Tool | Phiên bản tối thiểu | Link |
|---|---|---|
| **Go** | 1.25+ | https://go.dev/dl |
| **PostgreSQL** | 14+ | https://www.postgresql.org/download |
| **Redis** | 7+ | https://redis.io/download |
| **RabbitMQ** | 3.12+ | https://www.rabbitmq.com/download.html |
| **golang-migrate CLI** | latest | https://github.com/golang-migrate/migrate |
| **OpenSSL** | bất kỳ | thường đã có sẵn trên Linux/macOS; Windows dùng Git Bash |

Kiểm tra sau khi cài:

```bash
go version
psql --version
redis-cli --version
migrate -version
```

---

## 2. Clone & Cấu Hình Môi Trường

```bash
git clone <repo-url>
cd auth_service_tryon

# Tạo file .env từ template
cp .env.example .env
```

Mở `.env` và chỉnh các giá trị sau (phần còn lại giữ nguyên mặc định để chạy local):

```env
# PostgreSQL — đổi user/password nếu cần
POSTGRES_URL=postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable

# Redis instance 1 — user cache, OTP rate limit, sign_key
REDIS_URL=redis://localhost:6379

# Redis instance 2 — token storage, refresh token rotation
# QUAN TRỌNG: phải là instance khác, port khác với REDIS_URL
REDIS_TOKEN_URL=redis://localhost:6380

# RabbitMQ
AMQP_URL=amqp://guest:guest@localhost:5672/

# OTP Provider — để trống nếu chưa có provider thật
# Service vẫn chạy được, chỉ không gửi OTP thực
SEND_OTP_URI=
CLIENT_ID=
CLIENT_SECRET=
```

**Giải thích các biến quan trọng:**

| Biến | Ý nghĩa |
|---|---|
| `ACCESS_TOKEN_TTL_SECONDS` | Thời hạn access token (mặc định 900s = 15 phút) |
| `REFRESH_TOKEN_TTL_SECONDS` | Thời hạn refresh token (mặc định 604800s = 7 ngày) |
| `OTP_EXPIRATION_TIME` | OTP hết hạn sau N giây (mặc định 120s) |
| `OTP_RETRY_LIMIT` | Số lần nhập OTP sai tối đa trước khi khóa (mặc định 5) |
| `USER_ACTIVE_SESSION_LIMIT` | Số thiết bị đăng nhập đồng thời tối đa (mặc định 5) |
| `PRIVATE_KEY_PATH` | Đường dẫn tới RS256 private key — chỉ auth service dùng |
| `PUBLIC_KEY_PATH` | Đường dẫn tới RS256 public key — chia sẻ với các service khác |

---

## 3. Chuẩn Bị RS256 Keys

Keys **đã được tạo sẵn** trong `config/keys/`:

```
config/keys/
├── private.pem       ← RS256 private key (user JWT)
└── public.pem        ← RS256 public key (user JWT)
```

Bạn có thể dùng ngay mà không cần tạo lại. Nếu cần tạo lại (ví dụ deploy production):

```bash
# Tạo lại user JWT keys
openssl genrsa -out config/keys/private.pem 2048
openssl rsa -in config/keys/private.pem -pubout -out config/keys/public.pem
```

> ⚠️ **Lưu ý bảo mật:** `private.pem` đã được thêm vào `.gitignore`.
> **KHÔNG BAO GIỜ commit private key lên git.**

---

## 4. Khởi Động Infrastructure

Cần 4 services chạy trước khi start auth service.

### 4.1 PostgreSQL

```bash
# Khởi động PostgreSQL (nếu chưa chạy)
# macOS (Homebrew): brew services start postgresql
# Linux:            sudo systemctl start postgresql
# Windows:          net start postgresql-x64-<version>

# Tạo database
psql -U postgres -c "CREATE DATABASE auth_tryon;"
```

Kiểm tra kết nối:
```bash
psql -U postgres -d auth_tryon -c "SELECT 1;"
```

### 4.2 Redis Instance 1 (port 6379 — mặc định)

```bash
# Khởi động Redis instance đầu tiên
redis-server --port 6379 --daemonize yes
```

### 4.3 Redis Instance 2 (port 6380 — token storage)

Service cần **2 Redis riêng biệt** để tách biệt token state khỏi user cache:

```bash
# Khởi động Redis instance thứ hai trên port khác
redis-server --port 6380 --daemonize yes
```

Kiểm tra cả 2 instance:
```bash
redis-cli -p 6379 ping   # → PONG
redis-cli -p 6380 ping   # → PONG
```

### 4.4 RabbitMQ

```bash
# macOS (Homebrew): brew services start rabbitmq
# Linux:            sudo systemctl start rabbitmq-server
# Windows:          net start RabbitMQ

# Kiểm tra
rabbitmqctl status
```

Hoặc kiểm tra qua management UI (nếu đã cài plugin):
`http://localhost:15672` — user/pass mặc định: `guest/guest`

---

## 5. Chạy Database Migrations

Migrations tạo toàn bộ schema: bảng users, session_devices, admin_users, RBAC tables, và seed dữ liệu ban đầu.

### Cài migrate CLI

```bash
# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/latest/download/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Windows (dùng scoop hoặc download binary từ GitHub releases)
scoop install migrate
```

### Chạy migrations

```bash
# Từ thư mục gốc của project
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable" up
```

Kết quả kỳ vọng — 8 migrations áp dụng thành công:

```
20260404000001/u create_users (Xms)
20260404000002/u create_session_devices (Xms)
20260405000003/u normalize_timestamps_to_utc (Xms)
20260405000004/u add_user_address (Xms)
20260410000005/u create_admin_users (Xms)
20260410000006/u create_rbac_tables (Xms)
20260410000007/u seed_builtin_roles_permissions (Xms)
20260410000008/u seed_superadmin (Xms)
```

### Rollback (nếu cần)

```bash
# Rollback tất cả
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable" down

# Rollback 1 bước
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable" down 1
```

---

## 6. Build & Run Service

### Chạy trực tiếp (development)

```bash
go run ./cmd/server
```

Output khi khởi động thành công:

```
{"level":"info","fn":"main","step":"server_starting","addr":":8080"}
```

### Build binary (production / staging)

```bash
go build -o server.exe ./cmd/server   # Windows
go build -o server ./cmd/server       # Linux/macOS

# Chạy binary
./server
```

### Kiểm tra service đang chạy

```bash
# Test endpoint đăng ký (không cần auth)
curl -X POST http://localhost:8080/api/v1/phone \
  -H "Content-Type: application/json" \
  -d '{
    "metadata": {"device_id": "test-001", "device_os": "android", "device_name": "Test", "os_version": "13", "app_version": "1.0"},
    "phone": "0987654321",
    "email": "test@example.com"
  }'
```

Response kỳ vọng:
```json
{"code": 200, "success": true, "message": "success", "data": {...}, "hasNext": false, "hasPrevious": false}
```

> **Lưu ý:** pprof debug server tự động chạy tại `http://localhost:6060/debug/pprof/` — chỉ dùng nội bộ, không expose public.

---

## 7. API Endpoints

### User API (`/api/v1/`)

| Method | Endpoint | Mô tả | Auth |
|---|---|---|---|
| `POST` | `/api/v1/phone` | Đăng ký số điện thoại | Không |
| `POST` | `/api/v1/verify_otp` | Gửi OTP | Không |
| `POST` | `/api/v1/verify_otp` | Xác minh OTP | Không |
| `POST` | `/api/v1/login` | Đăng nhập bằng SĐT + mật khẩu | Không |
| `POST` | `/api/v1/token/refresh` | Làm mới token | Không |
| `POST` | `/api/v1/logout` | Đăng xuất | Bearer token |
| `GET`  | `/api/v1/profile` | Lấy thông tin cá nhân | Bearer token |
| `PUT`  | `/api/v1/reset_password/:user_id` | Đặt lại mật khẩu | Không |


**Format response chuẩn (tất cả endpoints):**
```json
{
  "code": 200,
  "success": true,
  "message": "success",
  "data": {},
  "hasNext": false,
  "hasPrevious": false
}
```

---

## 8. Cấu Trúc Thư Mục

```
auth_service_tryon/
│
├── cmd/
│   └── server/
│       └── main.go                        ← Entry point: DI wiring, khởi động Fiber server
│
├── config/
│   └── keys/
│       ├── private.pem                    ← RS256 private key — user JWT (KHÔNG commit)
│       └── public.pem                     ← RS256 public key — user JWT
│
├── internal/
│   │
│   ├── domain/                            ← Layer trong cùng — ZERO external dependencies
│   │   ├── entity/
│   │   │   ├── user.go                    ← UserAccount entity (unexported fields + constructor)
│   │   │   └── user_test.go
│   │   ├── valueobject/
│   │   │   ├── account_status.go          ← pending_verification / active / suspended / deleted
│   │   │   ├── phone.go                   ← Normalize phone: 0987... → 84987...
│   │   │   └── phone_test.go
│   │   └── errors.go                      ← Domain errors: ErrUserNotFound, ErrOTPInvalid...
│   │
│   ├── port/
│   │   ├── inbound/                       ← (reserved — hiện chưa dùng)
│   │   └── outbound/                      ← Interfaces mà usecase phụ thuộc vào
│   │       ├── user_repository.go
│   │       ├── session_device_repository.go
│   │       ├── token_repository.go
│   │       ├── cache_repository.go
│   │       ├── sign_key_repository.go
│   │       ├── rate_limiter.go
│   │       ├── otp_sender.go
│   │       └── revocation_event_publisher.go
│   │
│   ├── usecase/                           ← Application logic — 1 file = 1 use case
│   │   ├── register_phone.go              ← Đăng ký SĐT + email
│   │   ├── register_phone_test.go
│   │   ├── send_otp.go                    ← Gửi OTP qua SMS/Zalo/Email
│   │   ├── send_otp_test.go
│   │   ├── verify_otp.go                  ← Xác minh OTP, cấp sign_key
│   │   ├── verify_otp_test.go
│   │   ├── login_password.go              ← Đăng nhập SĐT + password, cấp token pair
│   │   ├── login_password_test.go
│   │   ├── refresh_token.go               ← Refresh token rotation
│   │   ├── refresh_token_test.go
│   │   ├── logout.go                      ← Thu hồi token, xóa session
│   │   ├── logout_test.go
│   │   ├── reset_password.go              ← Đặt lại mật khẩu bằng sign_key
│   │   ├── reset_password_test.go
│   │   ├── get_user_profile.go
│   │   ├── get_user_profile_test.go
│   │   └── dto/                           ← Input/Output DTOs
│   │       ├── login_dto.go
│   │       ├── otp_dto.go
│   │       ├── register_dto.go
│   │       └── profile_dto.go
│   │
│   └── adapter/
│       ├── inbound/
│       │   └── http/
│       │       ├── handler/               ← HTTP handlers — KHÔNG chứa business logic
│       │       │   ├── login_handler.go   ← Login, Refresh, Logout
│       │       │   ├── otp_handler.go     ← SendOTP, VerifyOTP
│       │       │   ├── password_handler.go← ResetPassword
│       │       │   ├── register_handler.go← RegisterPhone
│       │       │   └── profile_handler.go ← GetMyProfile
│       │       ├── middleware/
│       │       │   ├── verify_token.go    ← JWT RS256 validation (user)
│       │       │   └── request_id.go      ← Inject X-Request-ID vào context
│       │       └── response/
│       │           └── envelope.go        ← { code, success, message, data, hasNext, hasPrevious }
│       │
│       └── outbound/
│           ├── postgres/                  ← PostgreSQL adapters (dùng sqlc generated code)
│           │   ├── user_pg_repo.go
│           │   ├── session_device_pg_repo.go
│           │   ├── query/
│           │   │   ├── user.sql           ← Raw SQL queries
│           │   │   └── session_device.sql
│           │   ├── generated/             ← Auto-generated bởi sqlc (KHÔNG edit tay)
│           │   │   ├── db.go
│           │   │   ├── models.go
│           │   │   ├── user.sql.go
│           │   │   └── session_device.sql.go
│           │   └── sqlc.yaml              ← Cấu hình sqlc code generation
│           ├── redis/                     ← Redis adapters
│           │   ├── user_cache_repo.go     ← Cache user by phone/uuid (REDIS_URL)
│           │   ├── sign_key_repo.go       ← sign_key sau OTP verify (REDIS_URL)
│           │   ├── rate_limiter_repo.go   ← Rate limit OTP/reset (REDIS_URL)
│           │   └── token_repo.go          ← Token storage + rotation (REDIS_TOKEN_URL)
│           ├── amqp/
│           │   └── revocation_event_publisher.go  ← Publish token revoke → RabbitMQ
│           ├── sms/
│           │   └── otp_sender.go          ← Gửi OTP qua SMS/Zalo
│           ├── mailer/
│           │   └── otp_sender.go          ← Gửi OTP qua Email (SMTP)
│           └── otp/
│               └── router.go              ← Route OTP đến đúng provider (sms/zalo/email)
│
├── pkg/                                   ← Shared utilities — không phụ thuộc vào internal/
│   ├── config/
│   │   └── config.go                      ← Load tất cả biến môi trường từ .env
│   ├── jwt/
│   │   └── token_manager.go               ← RS256 sign/verify access + refresh token (user)
│   ├── logger/
│   │   └── logger.go                      ← Structured logging wrapper (logrus)
│   └── crypto/
│       ├── pbkdf2.go                      ← PBKDF2-SHA256 hash/verify password
│       └── pbkdf2_test.go
│
├── migrations/                            ← SQL migrations (golang-migrate format)
│   ├── 20260404000001_create_users.up.sql
│   ├── 20260404000001_create_users.down.sql
│   ├── 20260404000002_create_session_devices.up.sql
│   ├── 20260404000002_create_session_devices.down.sql
│   ├── 20260405000003_normalize_timestamps_to_utc.up.sql
│   ├── 20260405000003_normalize_timestamps_to_utc.down.sql
│   ├── 20260405000004_add_user_address.up.sql
│   ├── 20260405000004_add_user_address.down.sql
│   ├── 20260410000005_create_admin_users.up.sql
│   ├── 20260410000005_create_admin_users.down.sql
│   ├── 20260410000006_create_rbac_tables.up.sql
│   ├── 20260410000006_create_rbac_tables.down.sql
│   ├── 20260410000007_seed_builtin_roles_permissions.up.sql
│   ├── 20260410000007_seed_builtin_roles_permissions.down.sql
│   ├── 20260410000008_seed_superadmin.up.sql
│   └── 20260410000008_seed_superadmin.down.sql
│
├── scripts/
│   └── gen_admin_hash/
│       └── main.go                        ← Tiện ích tạo PBKDF2 hash cho admin password
│
├── docs/superpowers/
│   ├── specs/                             ← Design documents
│   └── plans/                             ← Implementation plans
│
├── .env.example                           ← Template biến môi trường — copy thành .env
├── .gitignore
├── go.mod
├── go.sum
└── GUIDE.md                               ← File này
```

### Quy tắc dependency (bất di bất dịch)

```
adapter/inbound → usecase → domain
adapter/outbound ← port ← usecase
```

| Layer | Được import bởi | Import được |
|---|---|---|
| `domain` | usecase, adapter/outbound | Chỉ stdlib |
| `port` | usecase, adapter | domain |
| `usecase` | adapter/inbound | domain, port |
| `adapter` | main.go | port, pkg |
| `pkg` | bất kỳ | stdlib, third-party |

> `domain` **không bao giờ** import framework hay infrastructure.
> `usecase` **không bao giờ** biết Fiber, PostgreSQL, Redis tồn tại.

### Ghi chú về sqlc

`internal/adapter/outbound/postgres/generated/` là code **tự động sinh** bởi sqlc từ các file SQL trong `query/`. **Không edit tay** các file trong `generated/`. Khi thêm query mới:
1. Thêm SQL vào `query/*.sql`
2. Chạy `sqlc generate` từ thư mục `internal/adapter/outbound/postgres/`

---

## 9. Chạy Tests

Tests sử dụng mock interfaces — **không cần DB, Redis hay RabbitMQ thật** để chạy.

### Chạy toàn bộ tests

```bash
go test ./...
```

### Chạy test của một use case cụ thể

```bash
# Ví dụ: chỉ test login
go test ./internal/usecase/ -run TestLoginPassword -v

# Chỉ test OTP
go test ./internal/usecase/ -run TestVerifyOTP -v

```

### Xem coverage

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Cấu trúc test mỗi use case** (theo convention của project):

| Test | Mô tả |
|---|---|
| `TestXxx_Success` | Happy path — đầu vào hợp lệ, kết quả đúng |
| `TestXxx_ValidationFailure` | Input không hợp lệ (phone rỗng, password sai format) |
| `TestXxx_BusinessFailure` | Vi phạm business rule (account bị khóa, OTP hết hạn) |
| `TestXxx_DependencyFailure` | Infrastructure lỗi (DB down, Redis timeout) |

---

## 10. Troubleshooting

### `panic: pgxpool connect: ...`
PostgreSQL chưa chạy hoặc sai connection string.
```bash
# Kiểm tra PostgreSQL đang chạy
psql -U postgres -c "SELECT 1;"
# Kiểm tra database tồn tại
psql -U postgres -l | grep auth_tryon
```

### `panic: redis: invalid URL scheme`
Sai format `REDIS_URL` hoặc `REDIS_TOKEN_URL` trong `.env`.
Format đúng: `redis://localhost:6379` (có prefix `redis://`).

### `panic: amqp revocation publisher: ...`
RabbitMQ chưa chạy.
```bash
rabbitmqctl status
# Hoặc kiểm tra port
nc -zv localhost 5672
```

### `no such file or directory: config/keys/private.pem`
Keys chưa tồn tại. Tạo lại theo hướng dẫn ở **Mục 3**.

### `migrate: Dirty database version X`
Migration bị gián đoạn giữa chừng. Buộc về trạng thái sạch:
```bash
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable" force <version>
# Sau đó chạy lại
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable" up
```

### `go: cannot find module providing...`
```bash
go mod download
go mod tidy
```

### Service chạy nhưng trả về lỗi 500 khi gọi API
Kiểm tra log trong terminal — mỗi lỗi đều có structured log kèm `fn` (function name) và `step`. Ví dụ:
```json
{"level":"error","fn":"LoginPassword","step":"user_not_found","phone":"84987654321"}
```
