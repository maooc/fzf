package fzf

import "testing"

func TestChunkCache(t *testing.T) {
	cache := NewChunkCache()
	chunk1p := &Chunk{}
	chunk2p := &Chunk{count: chunkSize}
	bm1 := ChunkBitmap{1}
	bm2 := ChunkBitmap{1, 2}
	cache.Add(chunk1p, "foo", bm1, 1)
	cache.Add(chunk2p, "foo", bm1, 1)
	cache.Add(chunk2p, "bar", bm2, 2)

	{ // chunk1 is not full
		cached := cache.Lookup(chunk1p, "foo")
		if cached != nil {
			t.Error("Cached disabled for non-full chunks", cached)
		}
	}
	{
		cached := cache.Lookup(chunk2p, "foo")
		if cached == nil || cached[0] != 1 {
			t.Error("Expected bitmap cached", cached)
		}
	}
	{
		cached := cache.Lookup(chunk2p, "bar")
		if cached == nil || cached[1] != 2 {
			t.Error("Expected bitmap cached", cached)
		}
	}
	{
		cached := cache.Lookup(chunk1p, "foobar")
		if cached != nil {
			t.Error("Expected nil cached", cached)
		}
	}
}

func TestChunkCacheSearch(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1, 2, 3}

	cache.Add(chunk, "abc", bm, 3)
	cache.Add(chunk, "xyz", bm, 3)

	tests := []struct {
		key      string
		expected bool
	}{
		{"abc", false},
		{"xyz", false},
		{"abcd", true},
		{"ab", false},
		{"bc", false},
		{"xy", false},
		{"yz", false},
		{"a", false},
		{"x", false},
		{"z", false},
		{"", false},
		{"def", false},
		{"abcxyz", true},
		{"xyzabc", true},
	}

	for _, tc := range tests {
		result := cache.Search(chunk, tc.key)
		if (result != nil) != tc.expected {
			t.Errorf("Search(%q): found=%v, expected=%v", tc.key, result != nil, tc.expected)
		}
	}
}

func TestChunkCacheSearchPrefixSuffix(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}

	bmAbc := ChunkBitmap{1}
	bmXyz := ChunkBitmap{2}
	cache.Add(chunk, "abc", bmAbc, 1)
	cache.Add(chunk, "xyz", bmXyz, 1)

	result := cache.Search(chunk, "abcd")
	if result == nil {
		t.Errorf("Search for prefix 'abcd' should find 'abc'")
	}

	result = cache.Search(chunk, "xabc")
	if result == nil {
		t.Errorf("Search for suffix 'xabc' should find 'abc'")
	}

	result = cache.Search(chunk, "axyz")
	if result == nil {
		t.Errorf("Search for suffix 'axyz' should find 'xyz'")
	}
}

func TestChunkCacheRetire(t *testing.T) {
	cache := NewChunkCache()
	chunk1 := &Chunk{count: chunkSize}
	chunk2 := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk1, "foo", bm, 1)
	cache.Add(chunk2, "bar", bm, 1)

	if cache.Lookup(chunk1, "foo") == nil {
		t.Error("chunk1 should be cached")
	}
	if cache.Lookup(chunk2, "bar") == nil {
		t.Error("chunk2 should be cached")
	}

	cache.retire(chunk1)

	if cache.Lookup(chunk1, "foo") != nil {
		t.Error("chunk1 should be retired")
	}
	if cache.Lookup(chunk2, "bar") == nil {
		t.Error("chunk2 should still be cached")
	}
}

func TestChunkCacheClear(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk, "foo", bm, 1)
	cache.Add(chunk, "bar", bm, 1)

	if cache.Lookup(chunk, "foo") == nil {
		t.Error("foo should be cached")
	}

	cache.Clear()

	if cache.Lookup(chunk, "foo") != nil {
		t.Error("cache should be cleared")
	}
	if cache.Lookup(chunk, "bar") != nil {
		t.Error("cache should be cleared")
	}
}

func TestChunkCacheEmptyKey(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk, "", bm, 1)

	if cache.Lookup(chunk, "") != nil {
		t.Error("Empty key should not be cached")
	}
	if cache.Search(chunk, "") != nil {
		t.Error("Empty key search should return nil")
	}
}

func TestChunkCacheMaxMatchCount(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk, "foo", bm, queryCacheMax+1)

	if cache.Lookup(chunk, "foo") != nil {
		t.Errorf("Should not cache when matchCount > queryCacheMax (%d)", queryCacheMax)
	}
}
