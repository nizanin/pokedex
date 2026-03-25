package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(10 * time.Second)

	key := "test"
	val := []byte("hello")

	cache.Add(key, val)

	got, ok := cache.Get(key)
	if !ok {
		t.Errorf("expected key to exist")
	}

	if string(got) != "hello" {
		t.Errorf("expected 'hello', got %s", string(got))
	}
}

func TestCacheReap(t *testing.T) {
	cache := NewCache(1 * time.Second)

	cache.Add("key", []byte("value"))

	time.Sleep(2 * time.Second)

	_, ok := cache.Get("key")
	if ok {
		t.Errorf("expected key to be deleted after TTL")
	}
}
