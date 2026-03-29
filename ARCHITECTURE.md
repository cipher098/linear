# Go Backend Architecture Template

This document describes the standard project structure, tech stack, and conventions used for Go backend services. Use this as the baseline for all new projects unless explicitly changed.

---

## Tech Stack

| Concern | Choice | Version |
|---|---|---|
| Language | Go | 1.26 |
| HTTP Router | go-chi/chi | v5.2.5 |
| CORS | go-chi/cors | v1.2.2 |
| Database | PostgreSQL + pgx | v5.9.1 |
| Cache / Queue | Redis (go-redis) | v9.18.0 |
| Background Jobs | hibiken/asynq | v0.26.0 |
| Auth Tokens | golang-jwt/jwt | v5.3.1 |
| Input Validation | go-playground/validator | v10.30.1 |
| UUID | google/uuid | v1.6.0 |
| OTP SMS | 2factor.in (custom client) | — |
| Email | Resend (resend.com) | — |
| File Storage | Cloudflare R2 (S3-compatible) | — |
| Payment Gateway | PhonePe | — |
| Payout | Razorpay | — |
| Admin OAuth | Google OAuth 2.0 | golang.org/x/oauth2 v0.36.0 |
| API Docs | swaggo/swag | v1.16.4 |
| Migrations | golang-migrate | CLI tool |
| Test Assertions | stretchr/testify | v1.11.1 |
| Logging | Go stdlib slog (JSON) | — |
| Env Vars | joho/godotenv | v1.5.1 |
| Linter | golangci-lint | — |

---

## Architecture Pattern

**Hexagonal Architecture** (also called Ports & Adapters). The domain never imports infrastructure — all dependencies flow inward via interfaces.

```
┌──────────────────────────────────┐
│         HTTP Layer               │  delivery/http/handler, middleware, router
└─────────────┬────────────────────┘
              │ calls interfaces
┌─────────────▼────────────────────┐
│       Use Case / Service         │  internal/usecase/{domain}/service.go
└──────────┬──────────┬────────────┘
           │          │ calls interfaces
    ┌──────▼──┐  ┌────▼──────────┐
    │  Repos  │  │  Ext. Adapters │
    │(postgres)│  │ sms/email/jwt │
    └─────────┘  └───────────────┘

    Domain Layer — entity + port (interfaces only, no imports)
```

### Layer rules
- `domain/entity` — pure Go structs, no imports outside stdlib
- `domain/port` — interfaces only; imported by use cases AND adapters
- `internal/usecase` — business logic; depends only on port interfaces
- `internal/repository/postgres` — implements `port.XRepository`
- `external/*` — implements `port.XService` (SMS, email, JWT, cache, etc.)
- `delivery/http` — HTTP only; calls use case interfaces, never repos directly

---

## Directory Structure

```
{project}/
├── config/
│   └── config.go                   All env vars loaded into typed structs at startup
│
├── migrations/
│   ├── 000001_create_{table}.up.sql
│   └── 000001_create_{table}.down.sql
│
├── src/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go             Wire everything: repos → services → handlers → router → server
│   │
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── entity/             Pure domain models (structs + methods, no DB/HTTP tags beyond json/db)
│   │   │   ├── port/
│   │   │   │   ├── service.go      Use case interfaces + their input/output types
│   │   │   │   ├── repository.go   Repository interfaces
│   │   │   │   └── external.go     External service interfaces (SMS, email, cache, payment, etc.)
│   │   │   └── apperror/
│   │   │       └── errors.go       Sentinel errors + AppError wrapper for human-readable messages
│   │   │
│   │   ├── repository/
│   │   │   └── postgres/           One file per entity; implements port.XRepository
│   │   │
│   │   └── usecase/
│   │       └── {domain}/
│   │           ├── service.go      Implements port.XService; holds all business logic
│   │           └── service_test.go Unit tests using testmock
│   │
│   ├── delivery/
│   │   ├── http/
│   │   │   ├── handler/            One handler file per domain; swaggo annotations on every endpoint
│   │   │   ├── middleware/         auth.go, logger.go, recover.go
│   │   │   ├── request/
│   │   │   │   └── decode.go       JSON decode + validate helper
│   │   │   ├── response/
│   │   │   │   └── response.go     Envelope: {success, data, error}; maps apperrors to HTTP status
│   │   │   ├── router.go           Chi router, CORS, middleware, all route mounts
│   │   │   └── server.go           http.Server with graceful shutdown
│   │   └── worker/
│   │       └── worker.go           Asynq consumer; one handler per job type
│   │
│   ├── external/
│   │   ├── cache/
│   │   │   └── redis.go            Implements port.CacheService (Set/Get/Delete/Exists/SetNX)
│   │   ├── cipher/
│   │   │   └── aes.go              AES-256-GCM Encrypt/Decrypt/Hash
│   │   ├── email/
│   │   │   └── resend.go           Implements port.EmailService
│   │   ├── oauth/
│   │   │   └── google.go           Implements port.OAuthService
│   │   ├── payment/
│   │   │   └── phonepe/
│   │   │       └── client.go       Implements port.PaymentGateway
│   │   ├── payout/
│   │   │   └── razorpay.go         Implements port.PayoutService
│   │   ├── queue/
│   │   │   └── asynq.go            Implements port.JobQueue
│   │   ├── sms/
│   │   │   └── twofactor.go        Implements port.SMSService via 2factor.in template API
│   │   ├── token/
│   │   │   └── jwt.go              Implements port.TokenService
│   │   └── verification/
│   │       ├── qwikcilver.go       Implements port.VerificationService (headless browser)
│   │       └── mock.go             Dev/test mock that always returns valid
│   │
│   ├── pkg/
│   │   ├── contextkey/keys.go      Typed context keys (UserID, UserRole, UserEmail)
│   │   ├── logger/logger.go        slog JSON logger setup
│   │   ├── pagination/pagination.go Offset/limit helpers + Meta struct
│   │   └── testmock/
│   │       ├── mocks.go            Mocks for all port.XService (SMS, email, JWT, etc.)
│   │       └── repo_mocks.go       Mocks for all port.XRepository
│   │
│   └── docs/                       Auto-generated by `swag init`; never edit manually
│       ├── docs.go
│       ├── swagger.json
│       └── swagger.yaml
│
├── .env                            Local environment variables (gitignored)
├── .env.example                    Template — commit this, not .env
├── .golangci.yml                   Linter rules
├── docker-compose.yml              Local postgres + redis
├── go.mod
├── go.sum
└── Makefile
```

---

## Makefile Targets

```makefile
make build        # go build → bin/api
make run          # ./bin/api  (used by Render start command)
make dev          # go run ./src/cmd/api  (local dev)
make test         # go test ./src/...
make lint         # golangci-lint run
make docs         # swag init → regenerate src/docs/
make migrate-up   # golang-migrate up (pass DB_DSN=...)
make migrate-down # golang-migrate down 1
```

---

## Conventions

### Errors
- Define sentinel errors in `apperror/errors.go`
- Wrap with `apperror.New(ErrBadRequest, "human message")` when you need a message
- `response.Error()` maps sentinels to HTTP status codes (404, 400, 401, 403, 409, 422, 429, 500)
- Never return raw DB errors to HTTP layer — always wrap with `fmt.Errorf("context: %w", err)`

### Repository pattern
- Each repo file implements one entity
- `Create` sets `ID = uuid.New()` if nil, sets `CreatedAt`/`UpdatedAt`
- Always wrap `pgx.ErrNoRows` → `apperror.ErrNotFound`
- Detect `pgErr.Code == "23505"` (unique violation) → `apperror.ErrConflict`

### Nullable DB columns
- Phone/email stored as `NULL` (not empty string) to avoid unique constraint issues
- Insert: `NULLIF($1, '')`
- Select: `COALESCE(phone, '')`

### Service wiring (main.go order)
1. Load config
2. Connect DB + Redis
3. Build external adapters (JWT, cipher, cache, SMS, email, OAuth, payment, payout, queue, verification)
4. Build repositories
5. Build use case services (inject repos + adapters)
6. Build HTTP handlers (inject services)
7. Build router
8. Start worker (Asynq)
9. Start HTTP server

### OTP flow
- Auth service generates OTP, stores in Redis as `otp:{contact}` (TTL 10 min)
- Rate limits via Redis: cooldown key (60s), attempts key (5/15min), IP key (10/hr)
- Phone delivery: 2factor.in template API `GET /API/V1/{key}/SMS/{phone}/{otp}/{template}`
- Email delivery: Resend API
- Dev mode (`OTP_DEV_MODE=true`): logs OTP, skips external calls

### Background jobs (Asynq)
- Enqueue in use case service after state change
- Worker handles: lock expiry, buy-request matching, seller payouts
- Jobs are idempotent — check current state before acting

### API documentation
- Every handler has `// @Summary`, `// @Tags`, `// @Param`, `// @Success`, `// @Failure` annotations
- Run `make docs` after adding/changing endpoints
- Never edit `src/docs/` manually

### Environment variables
- `requireEnv(key)` panics at startup if missing — use for secrets
- `getEnv(key, default)` for optional config
- `getEnvAny(key1, key2, default)` for fallback keys (e.g. `APP_PORT`/`PORT` for Render)

---

## Environment Variables

```env
# App
APP_ENV=development
APP_PORT=8080
APP_BASE_URL=http://localhost:8080

# Database
DB_DSN=postgres://user:pass@host:5432/dbname

# Redis
REDIS_URL=rediss://...          # full URL (Upstash); takes priority
REDIS_ADDR=localhost:6379       # fallback if no URL
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_ACCESS_SECRET=
JWT_REFRESH_SECRET=
JWT_ACCESS_TTL_MINUTES=15
JWT_REFRESH_TTL_DAYS=30

# Encryption
CIPHER_KEY=32-byte-hex-key

# SMS (2factor.in)
TWOFACTOR_API_KEY=
TWOFACTOR_TEMPLATE=otp          # template name on 2factor.in dashboard

# Email (Resend)
RESEND_API_KEY=
RESEND_FROM=Vouchrs <noreply@vouchrs.in>

# Storage (Cloudflare R2)
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_ACCESS_KEY_SECRET=
R2_BUCKET=
R2_PUBLIC_URL=

# Payment (PhonePe)
PHONEPE_MERCHANT_ID=
PHONEPE_SALT_KEY=
PHONEPE_SALT_INDEX=
PHONEPE_ENV=UAT                 # UAT or PROD

# Payout (Razorpay)
RAZORPAY_KEY_ID=
RAZORPAY_KEY_SECRET=
RAZORPAY_ACCOUNT_NUMBER=

# Google OAuth (admin)
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=

# Admin
ADMIN_EMAILS=admin@example.com,admin2@example.com

# OTP
OTP_DEV_MODE=false              # true = log OTP, skip SMS/email
OTP_LENGTH=6

# Verification
VERIFICATION_DEV_MODE=false     # true = skip Qwikcilver, always pass

# Workers
ASYNQ_CONCURRENCY=10
```

---

## Deployment (Render)

- **Build command**: `make build`
- **Start command**: `make run`
- Render sets `PORT` env var — config reads it via `getEnvAny("APP_PORT", "PORT", "8080")`
- Use Supabase connection pooler (port `6543`) — Render free tier is IPv4 only
- Use Upstash Redis (`rediss://` URL) — set as `REDIS_URL`
