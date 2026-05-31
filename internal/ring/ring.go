package ring

import (
	"crypto/md5"
	"fmt"
	"sort"
	"sync"
)

const defaultVirtualNodes = 150

// Ring implements consistent hashing with virtual nodes.
// More virtual nodes = more even key distribution across physical nodes.
type Ring struct {
	mu           sync.RWMutex
	virtualNodes int
	keys         []uint32          // sorted hash ring
	hashMap      map[uint32]string // hash → node address
}

func New(virtualNodes int) *Ring {
	if virtualNodes <= 0 {
		virtualNodes = defaultVirtualNodes
	}
	return &Ring{
		virtualNodes: virtualNodes,
		hashMap:      make(map[uint32]string),
	}
}

func (r *Ring) AddNode(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < r.virtualNodes; i++ {
		h := hash(fmt.Sprintf("%s#%d", addr, i))
		r.keys = append(r.keys, h)
		r.hashMap[h] = addr
	}
	sort.Slice(r.keys, func(i, j int) bool { return r.keys[i] < r.keys[j] })
}

func (r *Ring) RemoveNode(addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < r.virtualNodes; i++ {
		h := hash(fmt.Sprintf("%s#%d", addr, i))
		delete(r.hashMap, h)
	}
	// Rebuild key slice without removed entries.
	var keys []uint32
	for _, k := range r.keys {
		if _, ok := r.hashMap[k]; ok {
			keys = append(keys, k)
		}
	}
	r.keys = keys
}

// Get returns the node responsible for the given key.
func (r *Ring) Get(key string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.keys) == 0 {
		return "", false
	}
	h := hash(key)
	idx := sort.Search(len(r.keys), func(i int) bool { return r.keys[i] >= h })
	if idx == len(r.keys) {
		idx = 0 // wrap around
	}
	return r.hashMap[r.keys[idx]], true
}

// Nodes returns all unique physical nodes on the ring.
func (r *Ring) Nodes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := make(map[string]bool)
	var nodes []string
	for _, addr := range r.hashMap {
		if !seen[addr] {
			seen[addr] = true
			nodes = append(nodes, addr)
		}
	}
	return nodes
}

func hash(s string) uint32 {
	h := md5.Sum([]byte(s))
	return uint32(h[0])<<24 | uint32(h[1])<<16 | uint32(h[2])<<8 | uint32(h[3])
}
