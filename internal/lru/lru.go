package lru

import "container/list"

// Cache is an O(1) get/put LRU cache backed by a doubly-linked list + hash map.
type Cache struct {
	cap   int
	items map[string]*list.Element
	list  *list.List
}

type entry struct {
	key   string
	value []byte
}

func New(capacity int) *Cache {
	return &Cache{
		cap:   capacity,
		items: make(map[string]*list.Element, capacity),
		list:  list.New(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.list.MoveToFront(el)
	return el.Value.(*entry).value, true
}

func (c *Cache) Put(key string, value []byte) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.list.MoveToFront(el)
		return
	}
	if c.list.Len() == c.cap {
		c.evict()
	}
	el := c.list.PushFront(&entry{key: key, value: value})
	c.items[key] = el
}

func (c *Cache) Delete(key string) {
	if el, ok := c.items[key]; ok {
		c.list.Remove(el)
		delete(c.items, key)
	}
}

func (c *Cache) Len() int { return c.list.Len() }

func (c *Cache) evict() {
	back := c.list.Back()
	if back == nil {
		return
	}
	c.list.Remove(back)
	delete(c.items, back.Value.(*entry).key)
}
