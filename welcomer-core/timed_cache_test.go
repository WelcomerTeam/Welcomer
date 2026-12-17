package welcomer

import (
	"testing"
	"time"
)

func TestTimedCacheGetPutAndEviction(t *testing.T) {
	cache := NewTimedCache[string, int](2, time.Minute)

	if value, ok := cache.Get("missing"); ok || value != 0 {
		t.Fatalf("Get(missing) = (%d, %t), want (0, false)", value, ok)
	}

	cache.Put("a", 1)
	cache.Put("b", 2)
	if value, ok := cache.Get("a"); !ok || value != 1 {
		t.Fatalf("Get(a) = (%d, %t), want (1, true)", value, ok)
	}
	cache.Put("c", 3)

	if _, ok := cache.Get("b"); ok {
		t.Error("least-recently-used key b was not evicted")
	}
	if value, ok := cache.Get("c"); !ok || value != 3 {
		t.Errorf("Get(c) = (%d, %t), want (3, true)", value, ok)
	}
}

func TestTimedCacheExpiresAndRefreshesExistingKey(t *testing.T) {
	cache := NewTimedCache[string, int](2, time.Minute)
	cache.Put("expired", 1)
	item := cache.cache["expired"]
	item.lastAccess = time.Now().Add(-2 * time.Minute)
	cache.cache["expired"] = item

	if value, ok := cache.Get("expired"); ok || value != 0 {
		t.Errorf("Get(expired) = (%d, %t), want (0, false)", value, ok)
	}

	cache.Put("key", 1)
	cache.Put("key", 2)
	if value, ok := cache.Get("key"); !ok || value != 2 {
		t.Errorf("Get(updated key) = (%d, %t), want (2, true)", value, ok)
	}
}
