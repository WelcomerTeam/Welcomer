package welcomer

import "testing"

func TestLRUCacheGetPutAndEviction(t *testing.T) {
	cache := NewLRUCache[string, int](2)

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
	if value, ok := cache.Get("a"); !ok || value != 1 {
		t.Errorf("recently accessed key a = (%d, %t), want (1, true)", value, ok)
	}
	if value, ok := cache.Get("c"); !ok || value != 3 {
		t.Errorf("new key c = (%d, %t), want (3, true)", value, ok)
	}
}

func TestLRUCacheUpdatingExistingKey(t *testing.T) {
	cache := NewLRUCache[string, int](2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("a", 10)

	if value, ok := cache.Get("a"); !ok || value != 10 {
		t.Errorf("Get(updated a) = (%d, %t), want (10, true)", value, ok)
	}
	cache.Put("c", 3)
	if _, ok := cache.Get("b"); ok {
		t.Error("updating a should make b the least-recently-used key")
	}
}
