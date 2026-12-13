# System Design Document: Multi-Tenant IAM Service

## 1. Architecture Overview
The service follows a clean layered architecture in Go (`chi` HTTP router, `GORM` ORM, `PostgreSQL` database, and `goose` embedded migrations):

- **Transport Layer (`internal/handler`, `internal/middleware`):** Parses JSON requests, verifies JWT signatures (`401`), enforces permission codes (`403`), and maps domain errors to HTTP status codes (`400`, `404`, `409`).
- **Business Logic Layer (`internal/service`):** Coordinates password verification, token issuance/rotation, permission cache invalidation, and asynchronous/transactional audit logging.
- **Data Access Layer (`internal/repository`):** Encapsulates all PostgreSQL queries and ACID transactions, requiring an explicit `tenant_id` parameter on every tenant-scoped query.

---

## 2. Tenant Isolation Strategy
We use a **Shared-Database, Shared-Schema** multi-tenancy model with strict application-layer tenant scoping:

1. **Decoupled Identity vs. Membership:** Global human credentials live in `users` (`email` unique globally), while organization access lives in `tenant_memberships (tenant_id, user_id, status)`. A single user can belong to multiple organizations with distinct roles in each.
2. **Zero-Trust Token Scoping:** Clients never pass `tenant_id` in headers, query strings, or request bodies for authenticated operations. Instead, `tenant_id` (`tid`) is bound inside the signed JWT at login and injected into `context.Context` by `Authenticate` middleware.
3. **Anti-Enumeration (`404` over `403`):** Every repository query joins `tenant_memberships` and filters by `tenant_id = ?`. If Tenant A requests a UUID belonging to Tenant B, `RowsAffected == 0` returns `404 Not Found` rather than `403 Forbidden`, preventing cross-tenant resource enumeration.

---

## 3. RBAC & Token Design
- **Normalized RBAC Model:** `roles` (scoped per `tenant_id`) map to global `permissions` (`resource:action` codes such as `user:create`, `role:assign`, `audit:read`) via `role_permissions`, and are bound to users per tenant via `user_tenant_roles`.
- **Hybrid Token Strategy:**
  - **Access Token (JWT, HS256, 15-minute TTL):** Carries `sub` (`user_id`), `tid` (`tenant_id`), and `exp`. Validated statelessly with zero database hits per API request.
  - **Refresh Token (Opaque 32-byte CSPRNG, 7-day TTL):** Stored as a SHA-256 hash (`token_hash`) in PostgreSQL. Every `/auth/refresh` call atomically revokes the old token (`revoked_at = NOW()`) and issues a new pair inside a single transaction—blocking token replay attacks and enabling instant session revocation on logout or user deletion.
- **Permission Caching:** Effective user permissions (`map[string]struct{}`) are cached in memory per `tenantID:userID` under a `sync.RWMutex` with a 5-minute TTL and **write-through invalidation** (`InvalidateUser`) whenever roles are assigned, revoked, or a user is removed.

---

## 4. Scaling Approach
- **Stateless Horizontal Scaling:** API nodes are stateless except for the L1 in-memory `PermissionCache`, allowing seamless horizontal scaling behind an L7 load balancer.
- **Distributed Cache Coherency:** When scaling beyond one API replica, publish `tenantID:userID` eviction events via **Redis Pub/Sub** or **PostgreSQL `LISTEN/NOTIFY`** so all instances evict stale permissions immediately.
- **Database Indexing & Partitioning:** Composite indexes on `(tenant_id, user_id)` and `(tenant_id, created_at DESC)` keep tenant queries index-only. At high volume, `audit_logs` can be range-partitioned monthly by `created_at` and `refresh_tokens` pruned via a scheduled cleanup job.

---

## 5. Key Trade-Offs & Next Steps

| Decision | Benefit | Trade-Off & Mitigation |
| :--- | :--- | :--- |
| **Shared Schema vs. Schema-per-Tenant** | Simple migrations (`goose`), connection pooling, and cross-tenant user memberships. | Requires disciplined `WHERE tenant_id = ?` filtering; mitigated via repository signatures and PostgreSQL Row-Level Security (RLS) as a future defense-in-depth layer. |
| **Short JWT + Stateful Refresh Token** | Zero DB hits on normal reads while retaining instant revocation on logout/offboarding. | Up to 15-minute window before a deleted user's existing JWT expires; mitigated by checking `PermissionCache` (evicted immediately on deletion) on protected routes. |

**Next Steps:**
1. Add **PostgreSQL Row-Level Security (RLS)** policies bound to `SET LOCAL app.current_tenant_id` as database-level defense-in-depth.
2. Add **Redis-backed sliding-window rate limiting** on `/api/v1/auth/login` to mitigate credential stuffing.
3. Add **OIDC / SAML SSO** support via a `user_identities` table linked to `users`.
