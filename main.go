package main

import (
	"fmt"
	"log"
	"maps"
	"slices"
)

type CacheEntry struct {
	Key   string
	Value string
	Left  *CacheEntry
	Right *CacheEntry
}

type CacheStats struct {
	Hits      int
	Misses    int
	Evictions int
}

type LRUCache struct {
	capacity int
	first    *CacheEntry
	last     *CacheEntry
	m        map[string]*CacheEntry
	stats    CacheStats
}

func NewLRUCache(capacity int) (*LRUCache, error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("capacity must be positive, got %d", capacity)
	}
	newLRUCache := &LRUCache{capacity: capacity, first: nil, last: nil, m: map[string]*CacheEntry{}}
	return newLRUCache, nil
}

func (c *LRUCache) Get(key string) (string, bool) {
	oldLast := c.last
	entry, ok := c.m[key]
	if !ok {
		c.stats.Misses++
		return "", false
	}
	if entry.Right == nil {
		c.stats.Hits++
		return entry.Value, ok
	}
	if entry.Left == nil {
		entry.Right.Left = entry.Left
		c.first = entry.Right
		c.last = entry
		entry.Left = oldLast
		entry.Right = nil
		oldLast.Right = entry
		c.stats.Hits++
		return entry.Value, ok
	}
	entry.Right.Left = entry.Left
	entry.Left.Right = entry.Right
	c.last = entry
	c.last.Left = oldLast
	oldLast.Right = entry
	entry.Right = nil
	c.stats.Hits++
	return entry.Value, ok

}

func (c *LRUCache) Put(key string, value string) {
	oldLast := c.last
	entry, ok := c.m[key]
	if ok {
		entry.Value = value
		if entry.Right == nil {
			return
		}
		if entry.Left == nil {
			entry.Right.Left = entry.Left
			c.first = entry.Right
			c.last = entry
			entry.Left = oldLast
			entry.Right = nil
			oldLast.Right = entry
			return
		}
		entry.Right.Left = entry.Left
		entry.Left.Right = entry.Right
		c.last = entry
		c.last.Left = oldLast
		oldLast.Right = entry
		entry.Right = nil
		return

	}
	entry = &CacheEntry{Key: key, Value: value}
	c.m[key] = entry
	if c.first == nil {
		c.first = entry
		c.last = entry
		return
	}

	entry.Left = oldLast
	oldLast.Right = entry
	c.last = entry

	if c.Len() > c.capacity {
		if c.capacity == 1 {
			oldFirst := c.first
			c.first, c.last = entry, entry
			c.first.Right, c.last.Left = nil, nil
			delete(c.m, oldFirst.Key)
			c.stats.Evictions++
			return
		}
		oldFirst := c.first
		c.first = c.first.Right
		c.first.Left = nil
		delete(c.m, oldFirst.Key)
		c.stats.Evictions++

	}
}

func (c *LRUCache) Len() int {
	return len(c.m)
}

func (c *LRUCache) Keys() []string {
	return slices.Collect(maps.Keys(c.m))
}

func (c *LRUCache) Clear() { // Clear очищает данные кэша, но не сбрасывает статистику
	c.first, c.last = nil, nil
	c.m = make(map[string]*CacheEntry)
}

func (c *LRUCache) Delete(key string) bool {
	entry, ok := c.m[key]
	if !ok {
		return ok
	}
	switch {
	case entry == c.first && entry == c.last:
		c.first = nil
		c.last = nil
		delete(c.m, key)
		return true
	case entry == c.first:
		c.first = c.first.Right
		c.first.Left = nil
		delete(c.m, key)
		return true
	case entry == c.last:
		c.last = c.last.Left
		c.last.Right = nil
		delete(c.m, key)
		return true
	default:
		entry.Left.Right = entry.Right
		entry.Right.Left = entry.Left
		delete(c.m, key)
		return true
	}
}

func (c *LRUCache) Contains(key string) bool {
	_, ok := c.m[key]
	return ok
}

func (c *LRUCache) Clone() *LRUCache {
	if c.first == nil {
		clone, err := NewLRUCache(c.capacity)
		if err != nil {
			log.Fatal(err)
		}
		return clone
	}

	clone, err := NewLRUCache(c.capacity)
	if err != nil {
		log.Fatal(err)
	}
	for current := c.first; current != nil; current = current.Right {
		clone.Put(current.Key, current.Value)
	}
	return clone
}

func (c *LRUCache) Stats() CacheStats {
	stats := CacheStats{
		Hits:      c.stats.Hits,
		Misses:    c.stats.Misses,
		Evictions: c.stats.Evictions,
	}
	return stats
}

func (c *LRUCache) HitRate() float64 {
	// TODO: вычислите процент попаданий
	if c.stats.Hits+c.stats.Misses == 0 {
		return 0.0
	}
	return float64(c.stats.Hits) / (float64(c.stats.Hits) + float64(c.stats.Misses))

}

func main() {
	cache, err := NewLRUCache(3)
	if err != nil {
		log.Fatal(err)
	}

	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")
	cache.Get("a")         // "one", true - теперь "a" недавно использован
	cache.Put("d", "four") // Должно вытеснить "b" (наименее использованный)
	cache.Get("b")         // nil, false
	cache.Get("a")         // "one", true
	cache.Get("n")
	c := cache.Clone()
	c.Keys()
}
