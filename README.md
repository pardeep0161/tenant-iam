# Multi-Tenant User Management & IAM System (Go + PostgreSQL)

A multi-tenant Identity and Access Management (IAM) service built with Go, GORM, Chi, and PostgreSQL featuring strict tenant isolation, role-based access control (RBAC), JWT + refresh token rotation, cached permission checks, and audit logging.

---

## Prerequisites

- **Go 1.27+** (matches `go.mod` and uses native `go tool` support for database migrations)
- **Docker & Docker Compose** (for running PostgreSQL locally)

---

## Local Setup & Quickstart

### 1. Clone & Configure Environment
```bash
git clone https://github.com
cd tenant-iam
cp .env.example .env
```

### 2. Start PostgreSQL via Docker Compose
Only core runtime services are managed in `docker-compose.yml` to keep local development lightweight:
```bash
docker compose up -d
```

Verify the PostgreSQL container is healthy:
```bash
docker compose ps
```

### 3. Install Go Dependencies & Run the API Server
Embedded SQL migrations run **automatically** in sequential order when the server starts:
```bash
go mod tidy
go run ./cmd/api
```

Verify the health endpoint:
```bash
curl http://localhost:8080/health
# Expected: {"status":"ok"}
```

---

## Database Migrations (`go tool goose`)

We use [goose](https://github.com) registered as a native Go module tool (`go tool goose`), requiring **zero global CLI installations** and **zero extra Docker containers**.

- **One migration per table:** Schema changes are organized sequentially in `migrations/` (`YYYYMMDDHHMMSS_<action>.sql`) in foreign-key dependency order.
- **Auto-run on startup:** `migrations/embed.go` embeds all `.sql` files into the Go binary and executes pending migrations automatically via `goose.Up()` on server boot.

### Create a New Timestamped Migration
```bash
go tool goose -dir migrations create <migration_name> sql
```

### Manual Migration Commands (Optional)
```bash
# Check applied and pending migrations
go tool goose -dir migrations postgres "postgres://iam_user:iam_password@localhost:5432/tenant_iam?sslmode=disable" status

# Apply all pending migrations manually
go tool goose -dir migrations postgres "postgres://iam_user:iam_password@localhost:5432/tenant_iam?sslmode=disable" up

# Roll back the most recent migration
go tool goose -dir migrations postgres "postgres://iam_user:iam_password@localhost:5432/tenant_iam?sslmode=disable" down
```

### Reset Local Database (Fresh Volume)
```bash
docker compose down -v
docker compose up -d
```

---

## Seed Data Credentials

Initial seed data (`*_seed_initial_data.sql`) populates 3 tenants, 8 RBAC permissions, default roles (`admin`, `viewer`), and 2 test users (password for all seed users: **`Password123!`**):

| Tenant Name | Tenant Code | Status | Seed User Email | Role |
| :--- | :--- | :--- | :--- | :--- |
| Acme Corp | `acme` | `active` | `alice@acme.com` | `admin` |
| Globex Inc | `globex` | `active` | `alice@acme.com` | `viewer` |
| Globex Inc | `globex` | `active` | `bob@globex.com` | `admin` |
| Suspended Org | `suspended_org` | `suspended` | — | — |
