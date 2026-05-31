package lru_test

import (
	"testing"

	"github.com/hp-pandey/mini-distributed-cache/internal/lru"
)

func TestGetPut(t *testing.T) {
	c := lru.New(3)
	c.Put("a", []byte("1"))
	c.Put("b", []byte("2"))
	v, ok := c.Get("a")
	if !ok || string(v) != "1" {
		t.Fatalf("expected 1, got %s ok=%v", v, ok)
	}
}

func TestEvictsLRU(t *testing.T) {
	c := lru.New(2)
	c.Put("a", []byte("1"))
	c.Put("b", []byte("2"))
	c.Get("a") // promote a
	c.Put("c", []byte("3")) // b should be evicted
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a should still be present")
	}
}

func TestDelete(t *testing.T) {
	c := lru.New(3)
	c.Put("x", []byte("val"))
	c.Delete("x")
	if _, ok := c.Get("x"); ok {
		t.Fatal("expected x to be deleted")
	}
}
