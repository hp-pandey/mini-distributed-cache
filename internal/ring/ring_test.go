package ring_test

import (
	"testing"

	"github.com/hp-pandey/mini-distributed-cache/internal/ring"
)

func TestRing_ReturnsNode(t *testing.T) {
	r := ring.New(50)
	r.AddNode("node1:7001")
	r.AddNode("node2:7002")
	r.AddNode("node3:7003")

	node, ok := r.Get("my-key")
	if !ok || node == "" {
		t.Fatal("expected a node")
	}
}

func TestRing_ConsistentForSameKey(t *testing.T) {
	r := ring.New(100)
	r.AddNode("a:7001")
	r.AddNode("b:7002")

	n1, _ := r.Get("hello")
	n2, _ := r.Get("hello")
	if n1 != n2 {
		t.Fatalf("inconsistent: %s vs %s", n1, n2)
	}
}

func TestRing_RemoveNode(t *testing.T) {
	r := ring.New(50)
	r.AddNode("a:7001")
	r.AddNode("b:7002")
	r.RemoveNode("b:7002")
	if nodes := r.Nodes(); len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %v", nodes)
	}
}
