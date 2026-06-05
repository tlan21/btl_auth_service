# Auth Service — Kiến Trúc & Tối Ưu Truy Vấn

> Tổng hợp từ nghiên cứu thực tế (105 nguồn, 2025-2026) kết hợp với spec dự án.

---

## 1. Kiến Trúc Tổng Thể: Hexagonal Architecture

### Lý do chọn Hexagonal (Ports & Adapters)

| Tiêu chí | Hexagonal | Clean Architecture | DDD thuần |
|---|---|---|---|
| Phù hợp với dự án mid-size | ✅ Sweet spot | ⚠️ Quá ceremony | ⚠️ Overkill |
| Dễ test (mock port) | ✅ | ✅ | ✅ |
| Swap infra (DB, Redis, AMQP) | ✅ Chỉ swap adapter | ✅ | ❌ |
| Learning curve | Thấp | Cao | Rất cao |
| Phù hợp rule #1 dự án | ✅ Khớp hoàn toàn | ✅ | ⚠️ |

**Kết luận:** Hexagonal + DDD building blocks cho Domain layer là lựa chọn tối ưu nhất cho auth service này.

---

## 2. Cấu Trúc Thư Mục

```
auth-service/
├── cmd/
│   └── server/
│       └── main.go               # Entry point: wire DI, config, lifecycle ONLY
│
├── internal/
│   ├── domain/                   # Layer trong cùng — ZERO external dependencies
│   │   ├── entity/
│   │   │   ├── user.go           # UserAccount entity (unexported fields + constructor)
│   │   │   ├── session.go        # Session entity
│   │   │   ├── otp.go            # OTP value object
│   │   │   └── token.go          # Token claims value object
│   │   ├── valueobject/
│   │   │   ├── phone.go          # Phone normalization (0987... → 84987...)
│   │   │   ├── password.go       # PBKDF2-SHA256 logic
│   │   │   └── account_status.go # OPEN_ACC=0, TEMP_LOCK=1, BLOCKED=2
│   │   └── errors.go             # Domain errors (ErrUserNotFound, ErrOTPInvalid...)
│   │
│   ├── usecase/                  # Application logic — 1 file = 1 use case (rule #3)
│   │   ├── register_phone.go
│   │   ├── send_otp.go
│   │   ├── verify_otp.go
│   │   ├── login_password.go
│   │   ├── login_oauth.go
│   │   ├── refresh_token.go
│   │   ├── logout.go
│   │   ├── reset_password.go
│   │   └── dto/                  # Input/Output DTOs (defined inside usecase package)
│   │       ├── login_dto.go
│   │       ├── otp_dto.go
│   │       └── token_dto.go
│   │
│   ├── port/                     # Interfaces (Ports) — defined by usecase, implemented by adapters
│   │   ├── inbound/
│   │   │   └── auth_service.go   # Interface cho HTTP/gRPC handler gọi vào
│   │   └── outbound/
│   │       ├── user_repository.go
│   │       ├── session_repository.go
│   │       ├── token_repository.go
│   │       ├── otp_repository.go
│   │       ├── cache_repository.go
│   │       ├── event_publisher.go  # AMQP publish
│   │       ├── otp_sender.go       # SMS/Zalo/Email
│   │       └── oauth_validator.go  # Google/Facebook/Apple
│   │
│   └── adapter/
│       ├── inbound/
│       │   └── http/
│       │       ├── handler/        # HTTP handlers (NO business logic — rule #2)
│       │       │   ├── register_handler.go
│       │       │   ├── login_handler.go
│       │       │   ├── otp_handler.go
│       │       │   ├── logout_handler.go
│       │       │   └── token_handler.go
│       │       ├── middleware/
│       │       │   ├── verify_token.go   # JWT RS256 validation
│       │       │   └── rate_limit.go
│       │       └── response/
│       │           └── envelope.go       # { code, success, message, data, hasNext, hasPrevious }
│       └── outbound/
│           ├── postgres/
│           │   ├── user_pg_repo.go
│           │   └── otp_pg_repo.go
│           ├── mongodb/
│           │   └── session_mongo_repo.go
│           ├── redis/
│           │   ├── token_redis_repo.go
│           │   ├── user_cache_redis_repo.go
│           │   └── otp_rate_limit_redis_repo.go
│           ├── amqp/
│           │   └── event_publisher_amqp.go
│           ├── sms/
│           │   └── otp_sender_sms.go
│           └── oauth/
│               ├── google_validator.go
│               ├── facebook_validator.go
│               └── apple_validator.go
│
├── pkg/
│   ├── jwt/                      # RS256 sign/verify utilities
│   ├── logger/                   # Structured logging (request_id, step)
│   ├── config/                   # Env config loader
│   └── crypto/                   # PBKDF2-SHA256 helpers
│
└── config/
    ├── app.env
    └── keys/
        ├── private.pem            # RS256 private key (auth service only!)
        └── public.pem             # RS256 public key (distribute to other services)
```

### Quy tắc dependency (bất di bất dịch)

```
adapter/inbound → usecase → domain
adapter/outbound ← port ← usecase
```

- `domain` không import bất kỳ package ngoài stdlib
- `usecase` chỉ import `domain` và `port`
- `adapter` implement `port`, không bao giờ được import trực tiếp sang nhau

---

## 3. Domain Entities — Thiết Kế Đúng Cách

### UserAccount Entity

```go
// internal/domain/entity/user.go
type UserAccount struct {
    id             int64
    uuid           string
    phone          string  // normalized: 84xxxxxxxxx
    passwordHash   string
    verified       bool
    status         AccountStatus  // 0=OPEN, 1=TEMP_LOCK, 2=BLOCKED
    otpCode        *string
    otpExpiredAt   *time.Time
    otpRetryCount  int
    createdAt      time.Time
    modifiedAt     time.Time
}

// Constructor đảm bảo entity luôn ở trạng thái hợp lệ
func NewUserAccount(phone string, passwordHash string) (*UserAccount, error) {
    if !isValidPhone(phone) {
        return nil, ErrInvalidPhone
    }
    return &UserAccount{
        uuid:         uuid.NewString(),
        phone:        NormalizePhone(phone),
        passwordHash: passwordHash,
        verified:     false,
        status:       AccountOpen,
    }, nil
}

// Read-only getters — KHÔNG expose setter trực tiếp
func (u *UserAccount) ID() int64           { return u.id }
func (u *UserAccount) IsBlocked() bool     { return u.status == AccountBlocked }
func (u *UserAccount) CanLogin() error {
    switch u.status {
    case AccountTempLock:  return ErrAccountTempLocked
    case AccountBlocked:   return ErrAccountBlocked
    }
    return nil
}
```

> **Anti-pattern cần tránh:** Đừng bao giờ đặt `gorm:"primaryKey"` hay `json:"..."` trong entity domain.
> Tạo struct `UserModel` riêng ở adapter/outbound/postgres để map với DB.

---

## 4. Outbound Ports — Định Nghĩa Interface

```go
// internal/port/outbound/user_repository.go
type UserRepository interface {
    GetByPhone(ctx context.Context, phone string) (*entity.UserAccount, error)
    GetByID(ctx context.Context, id int64) (*entity.UserAccount, error)
    GetByUUID(ctx context.Context, uuid string) (*entity.UserAccount, error)
    Create(ctx context.Context, user *entity.UserAccount) error
    UpdatePassword(ctx context.Context, userID int64, passwordHash string) error
    UpdateOTP(ctx context.Context, userID int64, otp *string, expiredAt *time.Time) error
}

// internal/port/outbound/token_repository.go
type TokenRepository interface {
    Save(ctx context.Context, jti string, payload TokenPayload, ttl time.Duration) error
    Get(ctx context.Context, jti string) (*TokenPayload, error)
    MarkUsed(ctx context.Context, jti string) error
    IsUsed(ctx context.Context, jti string) (bool, error)
    Revoke(ctx context.Context, jti string) error
    RevokeAllByUserID(ctx context.Context, userID int64) error
}

// internal/port/outbound/event_publisher.go
type EventPublisher interface {
    PublishTokenRevoked(ctx context.Context, userID int64, jti string) error
}
```

---

## 5. Use Case — Ví Dụ LoginPassword

```go
// internal/usecase/login_password.go
type LoginPasswordUseCase struct {
    userRepo    port.UserRepository
    tokenRepo   port.TokenRepository
    sessionRepo port.SessionRepository
    cacheRepo   port.CacheRepository
    logger      logger.Logger
}

func (uc *LoginPasswordUseCase) Execute(ctx context.Context, req dto.LoginPasswordRequest) (*dto.LoginResponse, error) {
    const fn = "LoginPasswordUseCase.Execute"

    // 1. Lấy user (Redis cache → fallback PostgreSQL)
    user, err := uc.cacheRepo.GetUser(ctx, req.Phone)
    if err != nil || user == nil {
        user, err = uc.userRepo.GetByPhone(ctx, req.Phone)
        if err != nil {
            uc.logger.Error(fn, "user not found", req.Phone)
            return nil, domain.ErrUserNotFound
        }
        _ = uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour)
    }

    // 2. Verify password
    if !user.VerifyPassword(req.Password) {
        return nil, domain.ErrInvalidCredentials
    }

    // 3. Check account status
    if err := user.CanLogin(); err != nil {
        return nil, err
    }

    // 4. Generate token pair (RS256)
    // ... token generation logic

    return &dto.LoginResponse{...}, nil
}
```

---

## 6. Tối Ưu Truy Vấn Database

### 6.1 Connection Pooling — pgxpool v5

```go
// cmd/server/main.go
pool, err := pgxpool.New(ctx, os.Getenv("POSTGRES_URL"))
pool.Config().MaxConns = int32(runtime.NumCPU()*2 + 1)
pool.Config().MinConns = 5                          // giữ warm connections
pool.Config().MaxConnLifetime = 30 * time.Minute
pool.Config().MaxConnIdleTime = 5 * time.Minute

// Dùng pgxpool làm nguồn duy nhất, không để ORM tự tạo pool riêng
```

**Kiến trúc connection:**
```
Auth Service (pgxpool)
    └── pgBouncer (transaction pooling)
        └── PostgreSQL Primary  ← writes
        └── PostgreSQL Replica  ← reads (GetByPhone, GetByID)
```

> **Rule:** Cache (Redis) là tầng đầu tiên. DB chỉ được truy vấn khi cache miss.
> Cache được cập nhật SAU KHI persist DB thành công (rule #9 dự án).

### 6.2 Chọn ORM/Query Builder

| Layer | Tool | Lý do |
|---|---|---|
| User queries (hot path) | **sqlc** | Zero overhead, type-safe, login là critical path |
| Session queries | **sqlc** | Đơn giản, performance cần tối ưu |
| OTP queries | **sqlc** | Tránh reflection overhead của GORM |

**Cấu trúc sqlc:**
```
internal/adapter/outbound/postgres/
├── query/
│   ├── user.sql         # SQL queries
│   ├── otp.sql
│   └── session.sql
├── sqlc.yaml
└── generated/           # Auto-generated type-safe Go code
    ├── user.sql.go
    ├── otp.sql.go
    └── models.go
```

### 6.3 Tối Ưu Query Cụ Thể cho Auth

#### Query user by phone (hot path — được gọi mọi login)
```sql
-- query/user.sql
-- name: GetUserByPhone :one
SELECT id, uuid, phone, password_hash, verified, status,
       otp_code, otp_expiration_time, otp_retry_count
FROM user_accounts
WHERE phone = $1
  AND deleted_at IS NULL;

-- Index quan trọng nhất
CREATE UNIQUE INDEX idx_user_accounts_phone ON user_accounts (phone)
    WHERE deleted_at IS NULL;
```

#### Refresh Token Rotation — atomic check-and-mark
```sql
-- name: MarkTokenUsed :one
UPDATE token_records
SET used = true, used_at = NOW()
WHERE jti = $1 AND used = false
RETURNING jti, user_id, used;
-- Nếu RETURNING rỗng → token đã được dùng → replay attack!
```

#### Session management
```sql
-- name: GetOldestActiveSession :one
SELECT jti FROM session_devices
WHERE user_id = $1
  AND revoked = false
  AND device_platform != 2  -- không phải SmartTV
ORDER BY created_at ASC
LIMIT 1;

-- Index cho query này
CREATE INDEX idx_sessions_user_active ON session_devices (user_id, created_at)
    WHERE revoked = false;
```

### 6.4 PostgreSQL 18 Features — Áp Dụng

#### UUIDv7 cho session (thay UUIDv4)
```sql
-- session_devices dùng UUIDv7 làm JTI thay vì random UUIDv4
-- → index nhỏ hơn 22%, range query nhanh hơn
-- → có thể extract thời gian tạo từ UUID
jti UUID PRIMARY KEY DEFAULT uuidv7()
```

#### RETURNING OLD/NEW cho token rotation
```sql
UPDATE token_records
SET used = true
WHERE jti = $1
RETURNING old.used AS was_used, new.used AS is_used, user_id;
-- Thay vì phải SELECT trước rồi UPDATE
```

#### Composite index với low-cardinality first
```sql
-- Cho query sessions theo user + status
-- user_id là low cardinality hơn jti → đặt trước
CREATE INDEX idx_session_user_revoked ON session_devices (user_id, revoked, created_at);
-- PostgreSQL 18 Skip Scan sẽ tận dụng index này kể cả khi query chỉ lọc revoked=false
```

---

## 7. Redis Key Schema

| Key | TTL | Giá trị | Mục đích |
|---|---|---|---|
| `user.:{phone}` | 30 ngày | JSON UserAccount | Cache user lookup by phone |
| `user.:{uuid}` | 30 ngày | JSON UserAccount | Cache user lookup by UUID |
| `token.{jti}` | 1.2x token TTL | JSON TokenPayload | Validate token còn hiệu lực |
| `token.{jti}.used` | TTL gốc | `"true"` | Detect replay attack |
| `token.users_token.{userId}` | — | Set of JTIs | Track all sessions of user |
| `temp_sig_key:{userId}` | 10 phút | `[{sign_key, bound_user_id}]` | sign_key sau OTP verify |
| `otp_cooldown_{phone}_{provider}` | OTP_EXPIRATION_TIME | `"1"` | Chống spam OTP |
| `otp_rate:{phone}:daily` | đến 00:00 | counter | Rate limit OTP theo SĐT (max 3/ngày) |
| `otp_rate:{ip}:daily` | đến 00:00 | counter | Rate limit OTP theo IP |
| `reset_rate:{ip}` | 15 phút | counter | Rate limit reset password (max 3/15min) |
| `apple_public_keys` | 6 giờ | JSON | Cache Apple OAuth public keys |

**Tách 2 Redis instance (theo env config):**
- `REDIS_URL` → user cache, OTP rate limit, sign_key
- `REDIS_URL_TOKEN` → token storage, token rotation state

---

## 8. JWT — RS256 Implementation

```go
// pkg/jwt/jwt.go

// Private key CHỈ auth service giữ — KHÔNG bao giờ share
// Other services chỉ dùng public.pem để verify
type TokenManager struct {
    privateKey *rsa.PrivateKey  // loaded từ keys/private.pem
    publicKey  *rsa.PublicKey   // loaded từ keys/public.pem
}

// Access Token claims
type AccessTokenClaims struct {
    ID       int64  `json:"id"`
    UUID     string `json:"uuid"`
    Phone    string `json:"phone"`
    DeviceID string `json:"device_id"`
    JTI      string `json:"jti"`
    JTIRF    string `json:"jti_rf"`  // linked refresh token JTI
    Type     string `json:"type"`    // "access"
    jwt.RegisteredClaims
}

// Refresh Token Rotation — atomic in Redis
func (tm *TokenManager) RotateRefreshToken(ctx context.Context, oldJTI string) error {
    // 1. Atomic check: GET token.{oldJTI} → kiểm tra used=false
    // 2. Nếu used=true → REPLAY ATTACK → RevokeAllTokensOfUser
    // 3. SET token.{oldJTI}.used = "true"
    // 4. Phát token mới
}
```

---

## 9. Structured Logging (rule #7, #8, #13)

```go
// pkg/logger/logger.go
type AuthLogger interface {
    Info(fn string, step string, requestID string, fields ...any)
    Error(fn string, msg string, line int, fields ...any)
    Warn(fn string, step string, fields ...any)
}

// Format chuẩn: "FunctionName: error message in line N"
// Ví dụ: "RegisterPhone: phone number is invalid in line 199"

// TUYỆT ĐỐI KHÔNG LOG:
// - password, passwordHash
// - otp_code đầy đủ (chỉ log "OTP sent to ***321")
// - access_token, refresh_token đầy đủ (chỉ log jti)
// - sign_key đầy đủ
// - private key, secrets
```

---

## 10. Observability Stack

### OpenTelemetry — Trace DB calls

```go
// Instrument pgx với OTel — trace từng DB call
import "github.com/exaring/otelpgx"

pool, _ := pgxpool.NewWithConfig(ctx, pgxConfig)
pgxConfig.ConnConfig.Tracer = otelpgx.NewTracer()

// Span hierarchy:
// HTTP Request Span
//   └── UseCase Span (e.g. "LoginPassword")
//         ├── Redis GET user.:{phone}
//         ├── PG SELECT user_accounts WHERE phone=$1
//         └── Redis SET token.{jti}
```

### pprof — Production Profiling

```go
// cmd/server/main.go — internal port only, KHÔNG expose public
internalMux := http.NewServeMux()
internalMux.Handle("/debug/pprof/", http.DefaultServeMux)
go http.ListenAndServe("localhost:6060", internalMux)

// CPU profiling: luôn bật (overhead ~1-5%)
// Block/Mutex profiling: CHỈ bật khi investigate latency spike (overhead 5-20%)
```

### Context Propagation (bắt buộc)

```go
// MỌI repository method đều nhận ctx làm param đầu tiên
// MỌI external call phải có timeout

func (r *UserPGRepo) GetByPhone(ctx context.Context, phone string) (*entity.UserAccount, error) {
    ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
    defer cancel()  // LUÔN defer cancel ngay lập tức

    // Bind với HTTP request context → auto cancel khi client disconnect
    row := r.pool.QueryRow(ctx, sqlGetUserByPhone, phone)
    // ...
}
```

---

## 11. Security Checklist theo Rules Dự Án

| Rule | Implementation |
|---|---|
| RS256 JWT (rule #14) | `pkg/jwt/` dùng `crypto/rsa`, private key chỉ load trong auth service |
| Refresh Token Rotation (rule #15) | Redis atomic check `used` flag; replay → `RevokeAllTokensOfUser` |
| OTP qua POST body (rule #16) | Handler chỉ đọc OTP từ `req.Body`, không bao giờ từ query params |
| sign_key bound to user_id (rule #17) | Redis value: `{sign_key, bound_user_id}`, validate cả hai |
| Rate limit độc lập (rule #18) | `reset_password` có rate limiter riêng theo IP |
| Không log secrets (rule #8) | Logger wrapper mask password, token, sign_key |
| Cache sau DB (rule #9) | Mọi write: DB trước → cache sau |
| External calls qua adapter (rule #12) | SMS/Zalo/OAuth đều qua outbound adapter, log duration+result |

---

## 12. Dependency Injection (main.go)

```go
// cmd/server/main.go — Wire thủ công (Manual DI, Go-idiomatic)
func main() {
    cfg := config.Load()

    // Infrastructure
    pgPool    := postgres.NewPool(cfg.PostgresURL)
    redisCli  := redis.NewClient(cfg.RedisURL)
    redisToken := redis.NewClient(cfg.RedisTokenURL)
    mongoCli  := mongodb.NewClient(cfg.MongoURL)
    amqpConn  := amqp.NewConnection(cfg.AMQPUrl)
    tokenMgr  := jwt.NewTokenManager(cfg.PrivateKeyPath, cfg.PublicKeyPath)

    // Outbound Adapters
    userRepo    := postgres.NewUserRepo(pgPool)
    otpRepo     := postgres.NewOTPRepo(pgPool)
    sessionRepo := mongodb.NewSessionRepo(mongoCli)
    tokenRepo   := redis.NewTokenRepo(redisToken)
    cacheRepo   := redis.NewUserCacheRepo(redisCli)
    publisher   := amqp.NewEventPublisher(amqpConn)
    smsSender   := sms.NewSMSOTPSender(cfg.SendOTPURI, cfg.ClientID, cfg.ClientSecret, log)
    mailSender  := mailer.NewMailerOTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFromEmail, log)
    otpSender   := otp.NewRouter(map[string]outbound.OTPSender{
        "sms": smsSender,
        "zalo": smsSender,
        "email": mailSender,
    })

    // Use Cases
    loginUC      := usecase.NewLoginPassword(userRepo, tokenRepo, sessionRepo, cacheRepo, tokenMgr)
    registerUC   := usecase.NewRegisterPhone(userRepo, cacheRepo)
    sendOtpUC    := usecase.NewSendOTP(otpRepo, cacheRepo, otpSender)
    verifyOtpUC  := usecase.NewVerifyOTP(otpRepo, cacheRepo)
    refreshUC    := usecase.NewRefreshToken(tokenRepo, sessionRepo, tokenMgr, publisher)
    logoutUC     := usecase.NewLogout(tokenRepo, sessionRepo, publisher)
    resetPassUC  := usecase.NewResetPassword(userRepo, cacheRepo, tokenRepo)

    // Inbound Adapters (HTTP Handlers)
    r := router.New(loginUC, registerUC, sendOtpUC, verifyOtpUC, refreshUC, logoutUC, resetPassUC)
    r.Run(cfg.Port)
}
```

---

## 13. Standard Response Envelope (rule #5)

```go
// internal/adapter/inbound/http/response/envelope.go
type Response struct {
    Code        int         `json:"code"`
    Success     bool        `json:"success"`
    Message     string      `json:"message"`
    Data        interface{} `json:"data,omitempty"`
    HasNext     bool        `json:"hasNext"`
    HasPrevious bool        `json:"hasPrevious"`
}

func OK(data interface{}) Response {
    return Response{Code: 200, Success: true, Message: "success", Data: data}
}

func Error(code int, msg string) Response {
    return Response{Code: code, Success: false, Message: msg}
}
```

---

## 14. Test Strategy (rule #11)

Mỗi use case phải có 4 loại test:

```
usecase/
├── login_password_test.go
│   ├── TestLoginPassword_Success
│   ├── TestLoginPassword_ValidationFailure   (phone rỗng, password rỗng)
│   ├── TestLoginPassword_BusinessFailure     (sai password, account blocked)
│   └── TestLoginPassword_DependencyFailure   (DB down, Redis down)
```

**Mock strategy:**
```go
// Dùng interface mock — KHÔNG mock DB trực tiếp
// Port interface → mock trong test, real adapter trong prod
type mockUserRepo struct{}
func (m *mockUserRepo) GetByPhone(ctx context.Context, phone string) (*entity.UserAccount, error) {
    // return controlled test data
}
```

---

## 15. Tóm Tắt Stack Công Nghệ

| Layer | Technology | Lý do |
|---|---|---|
| HTTP Framework | **Chi** (testability) hoặc **Fiber** (performance) | Xem phân tích mục 16 |
| ORM/Query | **sqlc** | Zero overhead, type-safe, critical path |
| PostgreSQL Driver | **pgx v5 + pgxpool** | Native driver, bypass database/sql overhead |
| Connection Proxy | pgBouncer | Transaction pooling, shield DB from storms |
| Primary DB | **PostgreSQL 18** | AIO, UUIDv7, Skip Scan, RETURNING OLD/NEW |
| Session Store | **MongoDB** | Flexible schema cho session_device |
| Cache / Token | **Redis** | Fast token validation, OTP rate limit |
| Message Bus | **AMQP (RabbitMQ)** | Publish token revoke events sang services khác |
| JWT | RS256 (asymmetric) | Private key chỉ auth service, public key distribute |
| Tracing | OpenTelemetry + otelpgx | Trace mọi DB call với span hierarchy |
| Profiling | pprof + Pyroscope | Continuous profiling, post-incident analysis |
| DI | Manual DI (Wire nếu cần) | Go-idiomatic, compile-safe, zero deps |
| Architecture | **Hexagonal (Ports & Adapters)** | Swap infra dễ, testable, phù hợp rules |

---

## 16. HTTP Framework — Phân Tích & Lựa Chọn

### So sánh

| Framework | Performance | Testability | Ecosystem | Phù hợp auth service |
|---|---|---|---|---|
| **Fiber** | ⚡ Cao nhất (~3x Gin) | ⚠️ fasthttp không dùng `net/http` | ✅ Rate-limit, JWT, logging sẵn | ✅ Nếu ưu tiên latency |
| **Chi** | ✅ Tốt | ✅ Tốt nhất (stdlib-compatible) | ✅ Lightweight | ✅ Nếu ưu tiên testability |
| Echo | ✅ Tốt | ✅ | ✅ Validation built-in | ⚠️ Feature thừa cho auth service |
| Gin | ✅ Tốt | ✅ | ✅ Phổ biến nhất | ⚠️ Nặng hơn Chi, ít lợi thế |

### Khuyến nghị

**Chọn Chi nếu:**
- Muốn handler là `http.HandlerFunc` thuần stdlib → dễ unit test, không lock-in framework
- Hexagonal architecture được tôn trọng triệt để — adapter layer hoàn toàn độc lập
- Team quen Go standard library

```go
// Chi — handler thuần stdlib, dễ test
func (h *LoginHandler) Handle(w http.ResponseWriter, r *http.Request) {
    // parse, validate, call usecase, return envelope
}

// Test không cần khởi động server
req := httptest.NewRequest("POST", "/api/v2/login", body)
rec := httptest.NewRecorder()
handler.Handle(rec, req)
```

**Chọn Fiber nếu:**
- Auth service cần throughput cao (>10k req/s trên cùng hardware)
- Dùng `fasthttp.RequestCtx` không phải vấn đề với team
- Ưu tiên benchmark performance hơn stdlib compatibility

```go
// Fiber — nhanh hơn ~3x Gin theo benchmark 2025
app := fiber.New()
app.Use(limiter.New(limiter.Config{Max: 100, Expiration: 1 * time.Minute}))
app.Post("/api/v2/login", loginHandler.Handle)
```

### Kết luận cho dự án này

> **Khuyến nghị: Chi**
>
> Auth service là security-critical code. Testability quan trọng hơn raw performance.
> Chi cho phép test handler độc lập với framework, phù hợp Hexagonal architecture,
> và không có overhead phức tạp khi integrate với middleware bên thứ 3 (OpenTelemetry, pprof).
>
> Chuyển sang Fiber chỉ khi profiling thực tế (pprof) chứng minh framework là bottleneck.
