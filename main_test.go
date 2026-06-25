package main

import (
	"slices"
	"testing"
)

func TestGet(t *testing.T) {
	cache := NewLRUCache(3)
	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("d", "four")
	tests := []struct {
		key           string
		expectedIface interface{}
		expectedBool  bool
	}{{key: "a", expectedIface: "one", expectedBool: true},
		{key: "c", expectedIface: nil, expectedBool: false},
	}
	for _, tt := range tests {
		result, ok := cache.Get(tt.key)
		if result != tt.expectedIface || ok != tt.expectedBool {
			t.Errorf("Get(%s) = %v, %t, want %v, %t, last = %s", tt.key, result, ok, tt.expectedIface, tt.expectedBool, cache.last.Key)
		}
	}
	cache.Get("a")
	if cache.last.Key != "a" || cache.first.Key != "b" || cache.last.Left.Key != "d" {
		t.Errorf("after Get(\"a\") want last.Key = \"a\", first.Key = \"b\", last.Left.Key = \"d\", get %s, %s, %s", cache.last.Key, cache.first.Key, cache.last.Left.Key)
	}
	cache = NewLRUCache(3)
	result, ok := cache.Get("a")
	if result != nil || ok != false {
		t.Errorf("Get(\"a\") = %v, %t, want nil, false", result, ok)
	}
}

func TestPut(t *testing.T) {
	cache := NewLRUCache(3)

	tests := []struct {
		key   string
		value interface{}
	}{{key: "a", value: "one"},
		{key: "b", value: "three"},
		{key: "a", value: "two"},
		{key: "c", value: "four"},
	}
	for _, tt := range tests {
		cache.Put(tt.key, tt.value)
		if cache.m[tt.key].Key != tt.key {
			t.Errorf("Put(%s, %v), %t", tt.key, tt.value, cache.m[tt.key].Key == tt.key)
		}
	}
	cache.Put("d", "five")
	if cache.first.Key != "a" || cache.last.Key != "d" || cache.first.Right.Key != "c" || cache.last.Left.Key != "c" {
		t.Errorf("after Put(\"d\", \"five\") want first.Key = \"a\", last.Key = \"d\", first.Right.Key = \"c\", last.left.Key = \"c\", get %s, %s, %s, %s", cache.first.Key, cache.last.Key, cache.first.Right.Key, cache.last.Left.Key)
	}
	cache = NewLRUCache(1)
	tests = []struct {
		key   string
		value interface{}
	}{{key: "a", value: "one"},
		{key: "b", value: "three"},
	}
	for _, tt := range tests {
		cache.Put(tt.key, tt.value)
		if cache.m[tt.key].Key != tt.key {
			t.Errorf("Put(%s, %v), %t", tt.key, tt.value, cache.m[tt.key].Key == tt.key)
		}
	}
	if cache.first.Key != "b" || cache.last.Key != "b" || cache.first.Right != nil || cache.last.Left != nil {
		t.Errorf("after Put(\"b\", \"three\") first.Key = \"b\", last.Key = \"b\", get %s, %s", cache.first.Key, cache.last.Key)
	}
}

func TestLen(t *testing.T) {
	tests := []struct {
		capacity int
		expected int
	}{{capacity: 2, expected: 2}, {capacity: 4, expected: 3}}
	for _, tt := range tests {
		cache := NewLRUCache(tt.capacity)
		cache.Put("a", "one")
		cache.Put("b", "two")
		cache.Put("c", "three")
		result := cache.Len()
		if result != tt.expected {
			t.Errorf("Len() = %d, want %d", result, tt.expected)
		}
	}
}

func TestKeys(t *testing.T) {
	cache := NewLRUCache(3)
	slice := []string{"a", "b", "c"}
	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")
	result := cache.Keys()
	slices.Sort(result)
	for i := range result {
		if result[i] != slice[i] {
			t.Errorf("Keys() = %s, want %s", result[i], slice[i])
		}
	}
}

func TestClear(t *testing.T) {
	cache := NewLRUCache(3)
	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")
	cache.Clear()
	tests := []struct {
		key           string
		expectedIface interface{}
		expectedBool  bool
	}{{key: "a", expectedIface: nil, expectedBool: false},
		{key: "b", expectedIface: nil, expectedBool: false},
		{key: "c", expectedIface: nil, expectedBool: false},
	}
	for _, tt := range tests {
		result, ok := cache.Get(tt.key)
		if result != tt.expectedIface || ok != tt.expectedBool {
			t.Errorf("Get(%s) = %v, %t, want %v, %t, last = %s", tt.key, result, ok, tt.expectedIface, tt.expectedBool, cache.last.Key)
		}
	}

	cache.Clear() // для провеки на панику
}

func TestContains(t *testing.T) {
	cache := NewLRUCache(3)
	cache.Put("a", "one")
	cache.Put("b", "two")
	tests := []struct {
		key          string
		expectedBool bool
	}{{key: "a", expectedBool: true},
		{key: "b", expectedBool: true},
		{key: "c", expectedBool: false},
	}
	for _, tt := range tests {
		result := cache.Contains(tt.key)
		if result != tt.expectedBool {
			t.Errorf("Contains(%s) = %t, want %t", tt.key, result, tt.expectedBool)
		}

	}
}

func TestDelete(t *testing.T) {
	cache := NewLRUCache(5)
	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")
	cache.Put("d", "four")
	cache.Put("e", "five")

	tests := []struct {
		key      string
		expected bool
	}{{key: "f", expected: false},
		{key: "a", expected: true},
		{key: "e", expected: true},
		{key: "c", expected: true}}

	for _, tt := range tests {
		result := cache.Delete(tt.key)
		if result != tt.expected {
			t.Errorf("Delete(%s) = %t, want %t", tt.key, result, tt.expected)
		}
		switch {
		case tt.key == "a":
			if cache.first.Key != "b" || cache.first.Left != nil {
				t.Errorf("first.Key want \"b\" get %s, first.left want nil get %v", cache.first.Key, cache.first.Left)
			}
		case tt.key == "e":
			if cache.last.Key != "d" || cache.last.Right != nil {
				t.Errorf("last.Key want \"d\" get %s, last.right want nil get %v", cache.last.Key, cache.last.Right)
			}
		case tt.key == "c":
			if cache.m["b"] != cache.first || cache.m["d"] != cache.last || cache.m["d"].Left.Key != "b" || cache.m["b"].Right.Key != "d" {
				t.Errorf("first want \"b\", get %v, last want \"d\", get %v, d.left want \"b\", get %s, b.right want \"d\", get %s", cache.first, cache.last, cache.m["d"].Left.Key, cache.m["b"].Right.Key)
			}
		}
	}

}
