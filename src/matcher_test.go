package fzf

import (
	"sync"
	"testing"
	"time"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

func TestMatchResultCacheable(t *testing.T) {
	merger := EmptyMerger(revision{0, 0})
	result := MatchResult{merger: merger, passMerger: merger}

	// A merger with small count should be cacheable
	merger.count = 100
	if !result.cacheable() {
		t.Error("Expected result to be cacheable when merger has small count")
	}

	// A merger with large count should not be cacheable
	merger.count = mergerCacheMax + 1
	if result.cacheable() {
		t.Error("Expected result not to be cacheable when merger has large count")
	}
}

func TestMatchResultFinal(t *testing.T) {
	merger := EmptyMerger(revision{0, 0})
	result := MatchResult{merger: merger}

	merger.final = false
	if result.final() {
		t.Error("Expected result not to be final when merger is not final")
	}

	merger.final = true
	if !result.final() {
		t.Error("Expected result to be final when merger is final")
	}
}

func TestNewMatcher(t *testing.T) {
	cache := NewChunkCache()
	patternBuilder := func(runes []rune) *Pattern {
		return &Pattern{}
	}
	eventBox := util.NewEventBox()
	revision := revision{1, 2}

	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision, 0)

	if matcher.cache != cache {
		t.Error("Expected cache to be set correctly")
	}
	if matcher.sort != true {
		t.Error("Expected sort to be true")
	}
	if matcher.tac != false {
		t.Error("Expected tac to be false")
	}
	if matcher.eventBox != eventBox {
		t.Error("Expected eventBox to be set correctly")
	}
	if matcher.revision != revision {
		t.Errorf("Expected revision %v, got %v", revision, matcher.revision)
	}
	if matcher.partitions <= 0 {
		t.Error("Expected partitions to be positive")
	}
	if len(matcher.slab) != matcher.partitions {
		t.Error("Expected slab length to match partitions")
	}
	if len(matcher.sortBuf) != matcher.partitions {
		t.Error("Expected sortBuf length to match partitions")
	}
	if matcher.mergerCache == nil {
		t.Error("Expected mergerCache to be initialized")
	}
	if matcher.cancelScan == nil {
		t.Error("Expected cancelScan to be initialized")
	}
}

func TestNewMatcherWithThreads(t *testing.T) {
	cache := NewChunkCache()
	patternBuilder := func(runes []rune) *Pattern { return &Pattern{} }
	eventBox := util.NewEventBox()

	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 4)

	if matcher.partitions != 4 {
		t.Errorf("Expected 4 partitions, got %d", matcher.partitions)
	}
}

func TestMatcherReset(t *testing.T) {
	cache := NewChunkCache()
	var receivedPattern []rune
	patternBuilder := func(runes []rune) *Pattern {
		receivedPattern = runes
		return &Pattern{}
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	chunks := []*Chunk{}
	patternRunes := []rune("test")
	revision := revision{1, 0}

	matcher.Reset(chunks, patternRunes, false, true, true, revision)

	if string(receivedPattern) != "test" {
		t.Errorf("Expected pattern 'test', got %s", string(receivedPattern))
	}

	eventBox.Peek(reqRetry)
}

func TestMatcherResetWithCancel(t *testing.T) {
	cache := NewChunkCache()
	patternBuilder := func(runes []rune) *Pattern { return &Pattern{} }
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	chunks := []*Chunk{}
	patternRunes := []rune("test")
	revision := revision{1, 0}

	matcher.Reset(chunks, patternRunes, true, true, true, revision)

	eventBox.Peek(reqReset)
}

func TestMatcherScanEmptyChunks(t *testing.T) {
	cache := NewChunkCache()
	patternBuilder := func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true,
			true, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	request := MatchRequest{
		chunks:   []*Chunk{},
		pattern:  patternBuilder([]rune("test")),
		final:    true,
		sort:     true,
		revision: revision{0, 0},
	}

	result := matcher.scan(request)

	if result.merger == nil {
		t.Error("Expected merger to be non-nil for empty chunks")
	}
	if result.merger.Length() != 0 {
		t.Errorf("Expected empty merger, got length %d", result.merger.Length())
	}
	if result.cancelled {
		t.Error("Expected result not to be cancelled")
	}
}

func TestMatcherScanEmptyPattern(t *testing.T) {
	cache := NewChunkCache()
	chunkList := NewChunkList(cache, func(item *Item, data []byte) bool {
		item.text = util.ToChars(data)
		return true
	})

	chunkList.Push([]byte("test line 1"))
	chunkList.Push([]byte("test line 2"))
	chunkList.Push([]byte("other line"))

	snapshot, _, _ := chunkList.Snapshot(0)

	patternBuilder := func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true,
			true, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	request := MatchRequest{
		chunks:   snapshot,
		pattern:  patternBuilder([]rune("")),
		final:    true,
		sort:     true,
		revision: revision{0, 0},
	}

	result := matcher.scan(request)

	if result.merger == nil {
		t.Error("Expected merger to be non-nil")
	}
	if result.merger.Length() != 3 {
		t.Errorf("Expected 3 items for empty pattern, got %d", result.merger.Length())
	}
}

func TestMatcherScanWithPattern(t *testing.T) {
	cache := NewChunkCache()
	chunkList := NewChunkList(cache, func(item *Item, data []byte) bool {
		item.text = util.ToChars(data)
		return true
	})

	chunkList.Push([]byte("test line 1"))
	chunkList.Push([]byte("test line 2"))
	chunkList.Push([]byte("other line"))

	snapshot, _, _ := chunkList.Snapshot(0)

	patternBuilder := func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true,
			true, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	request := MatchRequest{
		chunks:   snapshot,
		pattern:  patternBuilder([]rune("test")),
		final:    true,
		sort:     true,
		revision: revision{0, 0},
	}

	result := matcher.scan(request)

	if result.merger == nil {
		t.Error("Expected merger to be non-nil")
	}
	if result.merger.Length() != 2 {
		t.Errorf("Expected 2 matching items, got %d", result.merger.Length())
	}
}

func TestMatcherCancelScan(t *testing.T) {
	cache := NewChunkCache()
	patternBuilder := func(runes []rune) *Pattern { return &Pattern{} }
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	if matcher.cancelScan.Get() {
		t.Error("Expected cancelScan to be false initially")
	}

	// CancelScan briefly sets cancelScan to true but then resets it
	// while holding the scanMutex lock. This is a synchronization
	// mechanism to prevent scans from proceeding.
	matcher.CancelScan()

	// After CancelScan completes, cancelScan should be false again
	// but the scanMutex should be locked (preventing scans)
	if matcher.cancelScan.Get() {
		t.Error("Expected cancelScan to be false after CancelScan completes")
	}

	// ResumeScan unlocks the scanMutex
	matcher.ResumeScan()

	if matcher.cancelScan.Get() {
		t.Error("Expected cancelScan to be false after ResumeScan call")
	}
}

func TestMatcherLoopBasic(t *testing.T) {
	cache := NewChunkCache()
	chunkList := NewChunkList(cache, func(item *Item, data []byte) bool {
		item.text = util.ToChars(data)
		return true
	})
	chunkList.Push([]byte("test item"))
	snapshot, _, _ := chunkList.Snapshot(0)

	patternBuilder := func(runes []rune) *Pattern {
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, true, CaseSmart, true, true,
			true, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		matcher.Loop()
	}()

	// Give the loop a moment to start
	matcher.Reset(snapshot, []rune("test"), false, true, true, revision{0, 0})

	// Wait a short time to allow processing (not ideal but sufficient
	// for a basic "doesn't crash" test)
	time.Sleep(50 * time.Millisecond)

	matcher.Stop()
	wg.Wait()
}

func TestMatcherMergerCaching(t *testing.T) {
	cache := NewChunkCache()
	chunkList := NewChunkList(cache, func(item *Item, data []byte) bool {
		item.text = util.ToChars(data)
		return true
	})
	chunkList.Push([]byte("test item 1"))
	chunkList.Push([]byte("test item 2"))
	snapshot, _, _ := chunkList.Snapshot(0)

	patternBuilder := func(runes []rune) *Pattern {
		// Create a cacheable pattern (simple fuzzy pattern without special syntax)
		return BuildPattern(cache, make(map[string]*Pattern),
			true, algo.FuzzyMatchV2, false, CaseSmart, true, true,
			false, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
	}
	eventBox := util.NewEventBox()
	matcher := NewMatcher(cache, patternBuilder, true, false, eventBox, revision{}, 1)

	request := MatchRequest{
		chunks:   snapshot,
		pattern:  patternBuilder([]rune("test")),
		final:    true,
		sort:     true,
		revision: revision{0, 0},
	}

	// Verify pattern is cacheable
	if !request.pattern.cacheable {
		t.Fatal("Pattern should be cacheable for this test")
	}

	result1 := matcher.scan(request)
	// Merger is cacheable if count is within limits and pattern is cacheable
	if result1.cacheable() != request.pattern.cacheable {
		t.Error("Result cacheability should match pattern cacheability when merger size allows")
	}

	// Test that cache key is used consistently - verify same pattern gives same cache key
	pattern2 := patternBuilder([]rune("test"))
	if request.pattern.CacheKey() != pattern2.CacheKey() {
		t.Error("Identical patterns should have identical cache keys")
	}
}

func TestPartialResultStructure(t *testing.T) {
	pr := partialResult{
		index:   5,
		matches: []Result{{}, {}, {}},
	}

	if pr.index != 5 {
		t.Errorf("Expected index 5, got %d", pr.index)
	}
	if len(pr.matches) != 3 {
		t.Errorf("Expected 3 matches, got %d", len(pr.matches))
	}
}

func TestRevisionBumpMajor(t *testing.T) {
	r := revision{major: 1, minor: 5}
	r.bumpMajor()

	if r.major != 2 {
		t.Errorf("Expected major version 2, got %d", r.major)
	}
	if r.minor != 0 {
		t.Errorf("Expected minor version 0 after bumpMajor, got %d", r.minor)
	}
}

func TestRevisionBumpMinor(t *testing.T) {
	r := revision{major: 1, minor: 5}
	r.bumpMinor()

	if r.major != 1 {
		t.Errorf("Expected major version 1, got %d", r.major)
	}
	if r.minor != 6 {
		t.Errorf("Expected minor version 6, got %d", r.minor)
	}
}

func TestRevisionCompatible(t *testing.T) {
	r1 := revision{major: 1, minor: 5}
	r2 := revision{major: 1, minor: 10}
	r3 := revision{major: 2, minor: 0}

	if !r1.compatible(r2) {
		t.Error("Expected revisions with same major to be compatible")
	}
	if r1.compatible(r3) {
		t.Error("Expected revisions with different major to be incompatible")
	}
}
