package main

import (
	"fmt"
)

type CacheEntry struct {
	Key   string
	Value interface{}
	Left  *CacheEntry
	Right *CacheEntry
}

type LRUCache struct {
	capacity int
	first    *CacheEntry
	last     *CacheEntry
	m        map[string]*CacheEntry
}

func NewLRUCache(capacity int) *LRUCache {
	if capacity <= 0 {
		return nil
	}
	newLRUCashe := &LRUCache{capacity: capacity, first: nil, last: nil, m: map[string]*CacheEntry{}}
	return newLRUCashe
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	oldLast := c.last
	value, ok := c.m[key]
	if ok {
		if value.Right == nil {
			return value.Value, ok
		} else if value.Left == nil {
			value.Right.Left = value.Left
			c.first = value.Right
			c.last = value
			value.Left = oldLast
			value.Right = nil
			oldLast.Right = value
			return value.Value, ok
		} else {
			value.Right.Left = value.Left
			value.Left.Right = value.Right
			c.last = value
			c.last.Left = oldLast
			oldLast.Right = value
			value.Right = nil
			return value.Value, ok
		}

	}
	return nil, false
}

func (c *LRUCache) Put(key string, value interface{}) {
	_, ok := c.Get(key)
	if ok {
		c.m[key].Value = value
	} else {
		c.m[key] = &CacheEntry{Key: key, Value: value}
		val, _ := c.m[key]
		if c.first == nil {
			c.first = val
			c.last = val
		} else {
			oldLast := c.last
			val.Left = oldLast
			oldLast.Right = val
			c.last = val

			if c.Len() > c.capacity {
				if c.capacity == 1 {
					oldFirst := c.first
					c.first, c.last = val, val
					c.first.Right, c.last.Left = nil, nil
					delete(c.m, oldFirst.Key)
				} else {
					oldFirst := c.first
					c.first = c.first.Right
					c.first.Left = nil
					delete(c.m, oldFirst.Key)
				}
			}
		}
	}

}

func (c *LRUCache) Len() int {
	return len(c.m)
}

func (c *LRUCache) Keys() []string {
	sKeys := make([]string, 0, c.Len())
	for k := range c.m {
		sKeys = append(sKeys, k)
	}
	return sKeys
}

func (c *LRUCache) Clear() {
	c.first, c.last = nil, nil
	keys := c.Keys()
	for _, k := range keys {
		delete(c.m, k)
	}
}

func (c *LRUCache) Delete(key string) bool {
	value, ok := c.m[key]
	if ok {
		switch {
		case value == c.first && value == c.last:
			c.first = nil
			c.last = nil
			delete(c.m, key)
			return true
		case value == c.first:
			c.first = c.first.Right
			c.first.Left = nil
			delete(c.m, key)
			return true
		case value == c.last:
			c.last = c.last.Left
			c.last.Right = nil
			delete(c.m, key)
			return true
		default:
			value.Left.Right = value.Right
			value.Right.Left = value.Left
			delete(c.m, key)
			return true
		}
	}
	return ok
}

func (c *LRUCache) Contains(key string) bool {
	_, ok := c.m[key]
	return ok
}

func (c *LRUCache) Clone() *LRUCache {
	// TODO: создать независимую копию с той же capacity
	return nil
}
func main() {
	cache := NewLRUCache(3)

	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")

	fmt.Println(cache.Get("a")) // "one", true - теперь "a" недавно использован

	cache.Put("d", "four") // Должно вытеснить "b" (наименее использованный)

	fmt.Println(cache.Get("b")) // nil, false
	fmt.Println(cache.Get("a")) // "one", true

}
