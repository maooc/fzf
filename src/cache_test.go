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

func TestChunkCacheEmptyKey(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	// Should not cache empty key
	cache.Add(chunk, "", bm, 1)
	cached := cache.Lookup(chunk, "")
	if cached != nil {
		t.Error("Should not cache empty key")
	}
}

func TestChunkCacheOverMaxCount(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	// Should not cache when match count exceeds queryCacheMax
	cache.Add(chunk, "test", bm, queryCacheMax+1)
	cached := cache.Lookup(chunk, "test")
	if cached != nil {
		t.Error("Should not cache when match count exceeds queryCacheMax")
	}
}

func TestChunkCacheClear(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk, "foo", bm, 1)
	if cache.Lookup(chunk, "foo") == nil {
		t.Error("Expected cached result")
	}

	cache.Clear()
	if cache.Lookup(chunk, "foo") != nil {
		t.Error("Should be cleared")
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
		t.Error("Expected chunk1 cached")
	}
	if cache.Lookup(chunk2, "bar") == nil {
		t.Error("Expected chunk2 cached")
	}

	cache.retire(chunk1)

	if cache.Lookup(chunk1, "foo") != nil {
		t.Error("chunk1 should be retired")
	}
	if cache.Lookup(chunk2, "bar") == nil {
		t.Error("chunk2 should still be cached")
	}
}

func TestChunkCacheSearch(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	cache.Add(chunk, "hello", bm, 1)

	// Exact match should use Lookup, not Search
	if result := cache.Lookup(chunk, "hello"); result == nil {
		t.Error("Expected to find exact match in Lookup")
	}
	if result := cache.Search(chunk, "hello"); result != nil {
		t.Error("Search does not do exact matches, should return nil")
	}

	// Prefix match should work (longest match - cache has "hello", searching for key with suffix added)
	// Search checks key[:len(key)-idx] and key[idx:]
	// For key "helloworld", it will check "helloworl" + "elloworld", etc. until it finds a substring
	if result := cache.Search(chunk, "xhello"); result == nil {
		t.Error("Expected to find prefix match when key starts with extra chars")
	}

	// Suffix match should work when cache has shorter string and search key has prefix
	if result := cache.Search(chunk, "helloworld"); result == nil {
		t.Error("Expected to find suffix match when key ends with extra chars")
	}

	// No match should return nil
	if result := cache.Search(chunk, "xyz"); result != nil {
		t.Error("Expected no match for xyz")
	}
}

func TestChunkCacheSearchEdgeCases(t *testing.T) {
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	// Empty chunk (not full)
	emptyChunk := &Chunk{}
	cache.Add(emptyChunk, "test", bm, 1)
	if cache.Search(emptyChunk, "test") != nil {
		t.Error("Should not search in non-full chunks")
	}

	// Empty key
	cache.Add(chunk, "", bm, 1)
	if cache.Search(chunk, "") != nil {
		t.Error("Should not search for empty key")
	}

	// Single character key - Search doesn't find exact matches (Lookup does)
	// Search checks key[:len(key)-idx] and key[idx:] starting at idx=1
	// For key of length 1, loop never executes
	cache.Add(chunk, "a", bm, 1)
	if cache.Search(chunk, "a") != nil {
		t.Error("Search should not find single character keys (use Lookup instead)")
	}
	if cache.Lookup(chunk, "a") == nil {
		t.Error("Lookup should find single character keys")
	}

	// Single character should be found when it's a prefix/suffix of longer key
	cache.Add(chunk, "ab", bm, 1)
	if cache.Search(chunk, "xab") == nil {
		t.Error("Expected to find via prefix removal (key has prefix chars)")
	}
	if cache.Search(chunk, "abx") == nil {
		t.Error("Expected to find via suffix removal (key has suffix chars)")
	}
}

func TestChunkCacheConcurrent(t *testing.T) {
	// This test is to ensure concurrent access doesn't cause race conditions
	cache := NewChunkCache()
	chunk := &Chunk{count: chunkSize}
	bm := ChunkBitmap{1}

	done := make(chan bool)
	go func() {
		for i := 0; i < 100; i++ {
			cache.Add(chunk, "key", bm, 1)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			cache.Lookup(chunk, "key")
		}
		done <- true
	}()

	<-done
	<-done
}
