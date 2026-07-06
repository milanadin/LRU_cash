package main

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity        int
		setup           []struct{ key, value string }
		key             string
		expected        string
		expectedBool    bool
		expectedLastKey string
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"d", "four"}}, key: "a", expected: "one", expectedBool: true, expectedLastKey: "a"},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"d", "four"}}, key: "c", expected: "", expectedBool: false, expectedLastKey: "d"},
		{capacity: 3, key: "a", expected: "", expectedBool: false, expectedLastKey: ""},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result, ok := cache.Get(tt.key)
		lastKey := ""
		if cache.last != nil {
			lastKey = cache.last.Key
		}
		assert.Equal(t, tt.expected, result)
		assert.Equal(t, tt.expectedBool, ok)
		assert.Equal(t, tt.expectedLastKey, lastKey)
	}

}

func TestPut(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity         int
		setup            []struct{ key, value string }
		expectedFirstKey string
		expectedLastKey  string
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "three"}, {"a", "two"}, {"c", "four"}}, expectedFirstKey: "b", expectedLastKey: "c"},
		{capacity: 1, setup: []struct{ key, value string }{{"a", "one"}, {"b", "three"}}, expectedFirstKey: "b", expectedLastKey: "b"},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "three"}, {"a", "two"}, {"c", "four"}, {"d", "five"}}, expectedFirstKey: "a", expectedLastKey: "d"},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
			assert.Equal(t, s.key, cache.m[s.key].Key)
		}
		assert.Equal(t, tt.expectedFirstKey, cache.first.Key)
		assert.Equal(t, tt.expectedLastKey, cache.last.Key)
	}

}

func TestLen(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity int
		expected int
		setup    []struct{ key, value string }
	}{
		{capacity: 2, expected: 2, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}},
		{capacity: 4, expected: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result := cache.Len()
		assert.Equal(t, tt.expected, result)
	}
}

func TestKeys(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity int
		setup    []struct{ key, value string }
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}},
	}
	slice := []string{"a", "b", "c"}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result := cache.Keys()
		slices.Sort(result)
		for i := range result {
			assert.Equal(t, slice[i], result[i])
		}
	}
}

func TestClear(t *testing.T) {
	t.Parallel()

	tests := []struct {
		capacity     int
		setup        []struct{ key, value string }
		key          string
		expected     string
		expectedBool bool
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}, key: "a", expected: "", expectedBool: false},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}, key: "b", expected: "", expectedBool: false},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}, key: "c", expected: "", expectedBool: false},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		cache.Clear()
		result, ok := cache.Get(tt.key)
		assert.Equal(t, tt.expected, result)
		assert.Equal(t, tt.expectedBool, ok)
	}
}

func TestContains(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity     int
		setup        []struct{ key, value string }
		key          string
		expectedBool bool
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}}, key: "a", expectedBool: true},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}}, key: "b", expectedBool: true},
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}}, key: "c", expectedBool: false},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(3)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result := cache.Contains(tt.key)
		assert.Equal(t, tt.expectedBool, result)
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity         int
		setup            []struct{ key, value string }
		key              string
		expected         bool
		expectedFirstKey string
		expectedLastKey  string
		expectedLeftKey  string
		expectedRightKey string
	}{
		{capacity: 5, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}, {"e", "five"}}, key: "f", expected: false},
		{capacity: 5, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}, {"e", "five"}}, key: "a", expected: true, expectedFirstKey: "b"},
		{capacity: 5, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}, {"e", "five"}}, key: "e", expected: true, expectedLastKey: "d"},
		{capacity: 5, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}, {"e", "five"}}, key: "c", expected: true, expectedFirstKey: "a", expectedLastKey: "e", expectedRightKey: "b", expectedLeftKey: "d"},
	}

	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result := cache.Delete(tt.key)
		assert.Equal(t, tt.expected, result)

		switch {
		case tt.key == "a":
			assert.Equal(t, tt.expectedFirstKey, cache.first.Key)
			assert.Nil(t, cache.first.Left)
		case tt.key == "e":
			assert.Equal(t, tt.expectedLastKey, cache.last.Key)
			assert.Nil(t, cache.last.Right)
		case tt.key == "c":
			assert.Equal(t, cache.first.Key, cache.m[tt.expectedFirstKey].Key)
			assert.Equal(t, cache.last.Key, cache.m[tt.expectedLastKey].Key)
			assert.Equal(t, tt.expectedRightKey, cache.m[tt.expectedLeftKey].Left.Key)
			assert.Equal(t, tt.expectedLeftKey, cache.m[tt.expectedRightKey].Right.Key)
		}
	}

}

func TestClone(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity int
		setup    []struct{ key, value string }
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}}},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		result := cache.Clone()
		assert.Equal(t, tt.capacity, result.capacity)
		assert.Equal(t, cache.first.Key, result.first.Key)
		assert.Equal(t, cache.first.Right.Key, result.first.Right.Key)
		assert.Equal(t, cache.last.Left.Key, result.last.Left.Key)
		assert.Equal(t, cache.last.Key, result.last.Key)
		assert.NotSame(t, cache.m[cache.first.Key], result.m[result.first.Key])
		assert.NotSame(t, cache.m[cache.first.Right.Key], result.m[result.first.Right.Key])
		assert.NotSame(t, cache.m[cache.last.Left.Key], result.m[result.last.Left.Key])
		assert.NotSame(t, cache.m[cache.last.Key], result.m[result.last.Key])
	}
}

func TestStats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity          int
		setup             []struct{ key, value string }
		get               []struct{ key string }
		expectedHits      int
		expectedMisses    int
		expectedEvictions int
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}}, get: []struct{ key string }{{"a"}, {"b"}, {"c"}, {"d"}}, expectedHits: 3, expectedMisses: 1, expectedEvictions: 1},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		for _, g := range tt.get {
			cache.Get(g.key)
		}
		assert.Equal(t, tt.expectedHits, cache.stats.Hits)
		assert.Equal(t, tt.expectedMisses, cache.stats.Misses)
		assert.Equal(t, tt.expectedEvictions, cache.stats.Evictions)
	}
}
func TestHitRate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		capacity        int
		setup           []struct{ key, value string }
		get             []struct{ key string }
		expectedHitRate float64
	}{
		{capacity: 3, setup: []struct{ key, value string }{{"a", "one"}, {"b", "two"}, {"c", "three"}, {"d", "four"}}, get: []struct{ key string }{{"a"}, {"b"}, {"c"}, {"d"}}, expectedHitRate: 0.75},
	}
	for _, tt := range tests {
		cache, err := NewLRUCache(tt.capacity)
		require.NoError(t, err)
		for _, s := range tt.setup {
			cache.Put(s.key, s.value)
		}
		for _, g := range tt.get {
			cache.Get(g.key)
		}
		assert.Equal(t, tt.expectedHitRate, cache.HitRate())
	}
}
