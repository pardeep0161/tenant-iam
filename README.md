# Multi-Tenant User Management & IAM System (Go + PostgreSQL)

A production-structured multi-tenant Identity and Access Management (IAM) service built with **Go 1.27**, **GORM**, **Chi**, and **PostgreSQL**, featuring strict tenant isolation, role-based access control (RBAC), JWT + refresh token rotation, write-through cached permission checks, and immutable audit logging.

---

## Architecture Highlights

- **Shared-Schema Multi-Tenancy (`tenant_id`):** Decouples global human identity (`users`) from organization membership (`tenant_memberships`) so a single user can belong to multiple tenants without duplicating credentials.
- **Zero-Trust Tenant Scoping:** `tenant_id` (`tid`) is extracted exclusively from cryptographically signed JWT claims—never from URL parameters or request payloads. Cross-tenant resource lookups return `404 Not Found` to prevent IDOR enumeration.
- **Stateless Speed + Stateful Revocation:** Short-lived HS256 JWT access tokens (`15m`) paired with SHA-256 hashed, single-use rotating refresh tokens (`7d`) stored in PostgreSQL.
- **RBAC with Write-Through Cache Invalidation:** Thread-safe (`sync.RWMutex`) TTL permission cache keyed by `tenantID:userID`, immediately evicted upon role assignment, revocation, or user removal.
- **Embedded Migrations:** SQL schema migrations (`migrations/*.sql`) are compiled directly into the Go binary via `//go:embed` and applied automatically on startup via `goose`.

---

## Prerequisites

- **Go 1.27+** (matches `go.mod` and uses native `go tool` support for database migrations)
- **Docker & Docker Compose** (for running PostgreSQL or the full containerized stack)

---

## Quickstart

### Option 1: Run Full Stack via Docker Compose (API + PostgreSQL)
Starts PostgreSQL with a healthcheck, builds the `golang:1.27-alpine` multi-stage API image, runs embedded migrations automatically, and exposes the API on `http://localhost:8080`:

```bash
docker compose up --build -d
```

Verify both containers are running and check the health endpoint:
```bash
docker compose ps
curl http://localhost:8080/health
# Expected: {"status":"ok"}
```

---

### Option 2: Run Locally with Go (PostgreSQL in Docker)

#### 1. Clone & Configure Environment
```bash
git clone https://github.com
cd tenant-iam
cp .env.example .env
```

#### 2. Start PostgreSQL via Docker Compose
```bash
docker compose up -d postgres
docker compose ps
```

#### 3. Install Go Dependencies & Run the API Server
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

## Running Automated Tests

Black-box unit and middleware tests live in the mirrored `tests/` directory (`tests/auth`, `tests/cache`, `tests/middleware`):

```bash
go test -v ./tests/...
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
docker compose up --build -d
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

---

## API Reference (`/api/v1`)

### Public Authentication

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Service health check |
| `POST` | `/api/v1/auth/login` | Exchange `{"tenant_code", "email", "password"}` for access + refresh tokens |
| `POST` | `/api/v1/auth/refresh` | Rotate `{"refresh_token"}` for a new access + refresh token pair |

### Protected Session & Profile (`Authorization: Bearer <token>`)

| Method | Endpoint | Permission | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/logout` | Authenticated | Revoke active refresh token |
| `GET` | `/api/v1/auth/me` | Authenticated | Get current user, active tenant, roles, and effective permissions |

### Tenant-Scoped User Management (`Authorization: Bearer <token>`)

| Method | Endpoint | Permission | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/users` | `user:read` | List active users in current tenant (`?limit=&offset=`) |
| `GET` | `/api/v1/users/{id}` | `user:read` | Get user details in current tenant (`404` if cross-tenant) |
| `POST` | `/api/v1/users` | `user:create` | Create user or attach existing user to current tenant |
| `PATCH` | `/api/v1/users/{id}` | `user:update` | Update user name or membership status (`active`/`inactive`) |
| `DELETE` | `/api/v1/users/{id}` | `user:delete` | Soft-delete tenant membership, revoke roles & refresh tokens |

### RBAC & Audit Logs (`Authorization: Bearer <token>`)

| Method | Endpoint | Permission | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/permissions` | `role:read` | List global permission catalog |
| `GET` | `/api/v1/roles` | `role:read` | List roles and assigned permissions for current tenant |
| `POST` | `/api/v1/roles` | `role:create` | Create a custom role with permissions in current tenant |
| `POST` | `/api/v1/users/{id}/roles/{roleId}` | `role:assign` | Assign a tenant role to a tenant user & evict permission cache |
| `DELETE` | `/api/v1/users/{id}/roles/{roleId}` | `role:assign` | Revoke a tenant role from a user & evict permission cache |
| `GET` | `/api/v1/audit-logs` | `audit:read` | List paginated immutable audit logs for current tenant |
