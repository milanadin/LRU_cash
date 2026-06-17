package main

import "fmt"

type CacheEntry struct {
	Key   string
	Value interface{}
	// TODO: добавьте поля для отслеживания использования
}

type LRUCache struct {
	capacity int
	// TODO: добавьте поля для хранения данных
}

func NewLRUCache(capacity int) *LRUCache {
	// TODO
	return nil
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	// TODO: найти элемент и отметить как использованный
	return nil, false
}

func (c *LRUCache) Put(key string, value interface{}) {
	// TODO: добавить/обновить элемент
	// TODO: при переполнении удалить наименее использованный
}

func (c *LRUCache) Len() int {
	return 0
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
