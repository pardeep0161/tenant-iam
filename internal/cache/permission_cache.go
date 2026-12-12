package cache

import (
	"sync"
	"time"

	"uuid"
)

type cacheEntry struct {
	perms     map[string]struct{} // O(1) lookup set of permission codes (e.g., "user:create")
	expiresAt time.Time
}

// PermissionCache caches resolved permission sets per (tenantID, userID) with TTL expiration.
type PermissionCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
}

func NewPermissionCache(ttl time.Duration) *PermissionCache {
	return &PermissionCache{
		entries: make(map[string]cacheEntry),
		ttl:     ttl,
	}
}

func compositeKey(tenantID, userID uuid.UUID) string {
	return tenantID.String() + ":" + userID.String()
}

// Get returns the cached permission set for (tenantID, userID) if present and unexpired.
func (c *PermissionCache) Get(tenantID, userID uuid.UUID) (map[string]struct{}, bool) {
	key := compositeKey(tenantID, userID)

	c.mu.RLock()
	entry, exists := c.entries[key]
	c.mu.RUnlock()

	if !exists || time.Now().UTC().After(entry.expiresAt) {
		return nil, false
	}
	return entry.perms, true
}

// Set stores a permission slice as an O(1) lookup set for (tenantID, userID).
func (c *PermissionCache) Set(tenantID, userID uuid.UUID, codes []string) {
	permSet := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		permSet[code] = struct{}{}
	}

	c.mu.Lock()
	c.entries[compositeKey(tenantID, userID)] = cacheEntry{
		perms:     permSet,
		expiresAt: time.Now().UTC().Add(c.ttl),
	}
	c.mu.Unlock()
}

// InvalidateUser removes cached permissions for a single user within a tenant (used on role assign/revoke).
func (c *PermissionCache) InvalidateUser(tenantID, userID uuid.UUID) {
	c.mu.Lock()
	delete(c.entries, compositeKey(tenantID, userID))
	c.mu.Unlock()
}

// InvalidateTenant clears all cached entries for a tenant (used when a role's permissions change).
func (c *PermissionCache) InvalidateTenant(tenantID uuid.UUID) {
	prefix := tenantID.String() + ":"

	c.mu.Lock()
	for k := range c.entries {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}
