package pokecache

import (
	"testing"
	"time"
)

func TestCachAddAndGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	key := "pikachu"
	value := []byte("electric")

	cache.Add(key, value)

	got, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected key to exist")
	}

	if string(got) != string(value) {
		t.Fatalf("expected %s, got %s", value, got)
	}
}
