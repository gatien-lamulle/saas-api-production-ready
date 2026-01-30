# SaaS API Production-Ready (Go)

A high-performance, secure, and scalable API built with Go, following **Clean Architecture** principles.

## 🚀 Features

- **Clean Architecture**: Domain-driven design (Entities -> UseCases -> Delivery).
- **Authentication**: JWT-based (Access + Refresh tokens) with revocation list in Redis.
- **Authorization (RBAC)**: Role-based access control (Admin, User).
- **Security**: 
  - Password hashing via `bcrypt`.
  - Global Security Headers (CORS, CSP, X-Frame-Options).
  - Rate limiting (Redis-backed).
- **Infrastructure**: 
  - PostgreSQL (GORM) with auto-migrations.
  - Redis for caching and rate limiting.
  - Docker Compose for effortless local setup.
- **Documentation**: OpenAPI 2.0 (Swagger) interactive UI.
- **Observability**: Structured JSON logging via `Uber-Zap`.

## 🛠 Tech Stack

- **Go**: 1.23+
- **Framework**: [Gin Gonic](https://github.com/gin-gonic/gin)
- **ORM**: [GORM](https://gorm.io/) (PostgreSQL)
- **Cache**: [Redis](https://github.com/redis/go-redis)
- **Security**: JWT-Go, Bcrypt
- **Logger**: Uber-Zap
- **Documentation**: Gin-Swagger

## 📦 Project Structure

```text
├── cmd/api/main.go            # Entry point & Wiring
├── docs/                      # Swagger specifications
├── internal/
│   ├── config/                # Environment config (Viper)
│   ├── delivery/              # Handlers & DTOs
│   ├── domain/                # Entities & Repository Interfaces
│   ├── middleware/            # Security, Auth, RBAC, RateLimit
│   ├── pkg/                   # Infrastructure helpers (DB, Redis, Logger)
│   ├── repository/            # Postgres implementation
│   └── usecase/               # Business Logic
├── scripts/                   # Validation & Test scripts
└── docker-compose.yml         # Local stack (Postgres + Redis)
```

## 🚥 Getting Started

### Prerequisites
- Go 1.23+
- Docker & Docker Compose
- `jq` (for E2E tests)

### Quick Start
1. **Initialize Containers**:
   ```bash
   make docker-up
   ```
2. **Run the API**:
   ```bash
   make run
   ```
   *The server starts on `http://localhost:8080`.*

3. **Explore documentation**:
   Visit [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## 🧪 Testing

### Unit Tests
```bash
make test
```
*Validated packages:* `pkg/security`, `usecase`, `delivery/auth`, `delivery/user`.

### End-to-End (E2E) Advanced
Ensure the app is running, then run:
```bash
make test-advanced
```
This script verifies:
1. **Registration & Login** flow.
2. **RBAC**: Regular users are forbidden from Admin routes (403).
3. **Admin Seeding**: Uses the default `admin@example.com` account.
4. **Pagination**: Verified on `/admin/users`.
5. **Rate Limiting**: Burst test triggers `429 Too Many Requests`.

## 🛠 Management Commands

| Command | Description |
|---------|-------------|
| `make db-reset` | Wipes volumes and restarts Postgres/Redis. |
| `make db-clear` | Truncates tables and flushes Redis (no restart). |
| `make build` | Compiles the binary to `saas-api`. |
| `make tidy` | Updates go.mod dependencies. |

## 🔑 Default Accounts
- **Admin**: `admin@example.com` / `adminpassword123`
- **User**: (Create via `/auth/register`)
