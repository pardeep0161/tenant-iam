# Database Entity-Relationship (ER) Diagram

```mermaid
erDiagram
    TENANTS ||--o{ TENANT_MEMBERSHIPS : "has members"
    USERS ||--o{ TENANT_MEMBERSHIPS : "belongs to"
    TENANTS ||--o{ ROLES : "defines"
    ROLES ||--o{ ROLE_PERMISSIONS : "grants"
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : "assigned to"
    TENANTS ||--o{ USER_TENANT_ROLES : "scopes"
    USERS ||--o{ USER_TENANT_ROLES : "holds"
    ROLES ||--o{ USER_TENANT_ROLES : "assigned via"
    TENANTS ||--o{ REFRESH_TOKENS : "scopes"
    USERS ||--o{ REFRESH_TOKENS : "owns"
    TENANTS ||--o{ AUDIT_LOGS : "records"
    USERS ||--o{ AUDIT_LOGS : "acts as"

    TENANTS {
        uuid id PK
        varchar code UK "e.g. acme, globex"
        varchar name
        varchar status "active | suspended"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    USERS {
        uuid id PK
        varchar email UK "Global unique identity"
        varchar full_name
        varchar password_hash
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    TENANT_MEMBERSHIPS {
        uuid id PK
        uuid tenant_id FK
        uuid user_id FK
        varchar status "active | inactive"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    ROLES {
        uuid id PK
        uuid tenant_id FK
        varchar name
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    PERMISSIONS {
        uuid id PK
        varchar code UK "e.g. user:read, role:assign"
        text description
    }

    ROLE_PERMISSIONS {
        uuid role_id PK,FK
        uuid permission_id PK,FK
    }

    USER_TENANT_ROLES {
        uuid tenant_id PK,FK
        uuid user_id PK,FK
        uuid role_id PK,FK
        timestamptz assigned_at
    }

    REFRESH_TOKENS {
        uuid id PK
        uuid user_id FK
        uuid tenant_id FK
        varchar token_hash UK "SHA-256 hash"
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    AUDIT_LOGS {
        uuid id PK
        uuid tenant_id FK
        uuid actor_user_id FK "Nullable (ON DELETE SET NULL)"
        varchar action "e.g. user.created, role.assigned"
        varchar target_type
        varchar target_id
        jsonb metadata
        timestamptz created_at
    }
```
