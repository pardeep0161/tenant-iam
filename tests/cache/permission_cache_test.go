package cache_test

import (
	"testing"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/cache"
)

func TestPermissionCache_TTLAndInvalidation(t *testing.T) {
	c := cache.NewPermissionCache(50 * time.Millisecond)
	tenantA := uuid.New()
	tenantB := uuid.New()
	userID := uuid.New()

	c.Set(tenantA, userID, []string{"user:read", "role:read"})

	// Tenant A hit
	perms, ok := c.Get(tenantA, userID)
	if !ok {
		t.Fatal("expected cache hit for tenantA")
	}
	if _, has := perms["user:read"]; !has {
		t.Fatal("expected user:read permission in cache")
	}

	// Tenant B isolation (same userID in different tenant must miss)
	if _, ok := c.Get(tenantB, userID); ok {
		t.Fatal("expected cache miss for tenantB")
	}

	// Explicit invalidation
	c.InvalidateUser(tenantA, userID)
	if _, ok := c.Get(tenantA, userID); ok {
		t.Fatal("expected cache miss after InvalidateUser")
	}

	// TTL expiration
	c.Set(tenantA, userID, []string{"audit:read"})
	time.Sleep(70 * time.Millisecond)
	if _, ok := c.Get(tenantA, userID); ok {
		t.Fatal("expected cache miss after TTL expiration")
	}
}
