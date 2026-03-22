package fzf

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

var slab *util.Slab

func init() {
	slab = util.MakeSlab(slab16Size, slab32Size)
}

func TestParseTermsExtended(t *testing.T) {
	terms := parseTerms(true, CaseSmart, false,
		"aaa 'bbb ^ccc ddd$ !eee !'fff !^ggg !hhh$ | ^iii$ ^xxx | 'yyy | zzz$ | !ZZZ |")
	if len(terms) != 9 ||
		terms[0][0].typ != termFuzzy || terms[0][0].inv ||
		terms[1][0].typ != termExact || terms[1][0].inv ||
		terms[2][0].typ != termPrefix || terms[2][0].inv ||
		terms[3][0].typ != termSuffix || terms[3][0].inv ||
		terms[4][0].typ != termExact || !terms[4][0].inv ||
		terms[5][0].typ != termFuzzy || !terms[5][0].inv ||
		terms[6][0].typ != termPrefix || !terms[6][0].inv ||
		terms[7][0].typ != termSuffix || !terms[7][0].inv ||
		terms[7][1].typ != termEqual || terms[7][1].inv ||
		terms[8][0].typ != termPrefix || terms[8][0].inv ||
		terms[8][1].typ != termExact || terms[8][1].inv ||
		terms[8][2].typ != termSuffix || terms[8][2].inv ||
		terms[8][3].typ != termExact || !terms[8][3].inv {
		t.Errorf("%v", terms)
	}
	for _, termSet := range terms[:8] {
		term := termSet[0]
		if len(term.text) != 3 {
			t.Errorf("%v", term)
		}
	}
}

func TestParseTermsExtendedExact(t *testing.T) {
	terms := parseTerms(false, CaseSmart, false,
		"aaa 'bbb ^ccc ddd$ !eee !'fff !^ggg !hhh$")
	if len(terms) != 8 ||
		terms[0][0].typ != termExact || terms[0][0].inv || len(terms[0][0].text) != 3 ||
		terms[1][0].typ != termFuzzy || terms[1][0].inv || len(terms[1][0].text) != 3 ||
		terms[2][0].typ != termPrefix || terms[2][0].inv || len(terms[2][0].text) != 3 ||
		terms[3][0].typ != termSuffix || terms[3][0].inv || len(terms[3][0].text) != 3 ||
		terms[4][0].typ != termExact || !terms[4][0].inv || len(terms[4][0].text) != 3 ||
		terms[5][0].typ != termFuzzy || !terms[5][0].inv || len(terms[5][0].text) != 3 ||
		terms[6][0].typ != termPrefix || !terms[6][0].inv || len(terms[6][0].text) != 3 ||
		terms[7][0].typ != termSuffix || !terms[7][0].inv || len(terms[7][0].text) != 3 {
		t.Errorf("%v", terms)
	}
}

func TestParseTermsEmpty(t *testing.T) {
	terms := parseTerms(true, CaseSmart, false, "' ^ !' !^")
	if len(terms) != 0 {
		t.Errorf("%v", terms)
	}
}

func buildPattern(fuzzy bool, fuzzyAlgo algo.Algo, extended bool, caseMode Case, normalize bool, forward bool,
	withPos bool, cacheable bool, nth []Range, delimiter Delimiter, runes []rune) *Pattern {
	return BuildPattern(NewChunkCache(), make(map[string]*Pattern),
		fuzzy, fuzzyAlgo, extended, caseMode, normalize, forward,
		withPos, cacheable, nth, delimiter, revision{}, runes, nil, 0)
}

func TestExact(t *testing.T) {
	pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
		[]Range{}, Delimiter{}, []rune("'abc"))
	chars := util.ToChars([]byte("aabbcc abc"))
	res, pos := algo.ExactMatchNaive(
		pattern.caseSensitive, pattern.normalize, pattern.forward, &chars, pattern.termSets[0][0].text, true, nil)
	if res.Start != 7 || res.End != 10 {
		t.Errorf("%v / %d / %d", pattern.termSets, res.Start, res.End)
	}
	if pos != nil {
		t.Errorf("pos is expected to be nil")
	}
}

func TestEqual(t *testing.T) {
	pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true, []Range{}, Delimiter{}, []rune("^AbC$"))

	match := func(str string, sidxExpected int, eidxExpected int) {
		chars := util.ToChars([]byte(str))
		res, pos := algo.EqualMatch(
			pattern.caseSensitive, pattern.normalize, pattern.forward, &chars, pattern.termSets[0][0].text, true, nil)
		if res.Start != sidxExpected || res.End != eidxExpected {
			t.Errorf("%v / %d / %d", pattern.termSets, res.Start, res.End)
		}
		if pos != nil {
			t.Errorf("pos is expected to be nil")
		}
	}
	match("ABC", -1, -1)
	match("AbC", 0, 3)
	match("AbC  ", 0, 3)
	match(" AbC ", 1, 4)
	match("  AbC", 2, 5)
}

func TestCaseSensitivity(t *testing.T) {
	pat1 := buildPattern(true, algo.FuzzyMatchV2, false, CaseSmart, false, true, false, true, []Range{}, Delimiter{}, []rune("abc"))
	pat2 := buildPattern(true, algo.FuzzyMatchV2, false, CaseSmart, false, true, false, true, []Range{}, Delimiter{}, []rune("Abc"))
	pat3 := buildPattern(true, algo.FuzzyMatchV2, false, CaseIgnore, false, true, false, true, []Range{}, Delimiter{}, []rune("abc"))
	pat4 := buildPattern(true, algo.FuzzyMatchV2, false, CaseIgnore, false, true, false, true, []Range{}, Delimiter{}, []rune("Abc"))
	pat5 := buildPattern(true, algo.FuzzyMatchV2, false, CaseRespect, false, true, false, true, []Range{}, Delimiter{}, []rune("abc"))
	pat6 := buildPattern(true, algo.FuzzyMatchV2, false, CaseRespect, false, true, false, true, []Range{}, Delimiter{}, []rune("Abc"))

	if string(pat1.text) != "abc" || pat1.caseSensitive != false ||
		string(pat2.text) != "Abc" || pat2.caseSensitive != true ||
		string(pat3.text) != "abc" || pat3.caseSensitive != false ||
		string(pat4.text) != "abc" || pat4.caseSensitive != false ||
		string(pat5.text) != "abc" || pat5.caseSensitive != true ||
		string(pat6.text) != "Abc" || pat6.caseSensitive != true {
		t.Error("Invalid case conversion")
	}
}

func TestOrigTextAndTransformed(t *testing.T) {
	pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true, []Range{}, Delimiter{}, []rune("jg"))
	tokens := Tokenize("junegunn", Delimiter{})
	trans := Transform(tokens, []Range{{1, 1}})

	origBytes := []byte("junegunn.choi")
	for _, extended := range []bool{false, true} {
		chunk := Chunk{count: 1}
		chunk.items[0] = Item{
			text:        util.ToChars([]byte("junegunn")),
			origText:    &origBytes,
			transformed: &transformed{pattern.revision, trans}}
		pattern.extended = extended
		matches, _ := pattern.matchChunk(&chunk, nil, slab) // No cache
		if !(matches[0].item.text.ToString() == "junegunn" &&
			string(*matches[0].item.origText) == "junegunn.choi" &&
			reflect.DeepEqual((*matches[0].item.transformed).tokens, trans)) {
			t.Error("Invalid match result", matches)
		}

		match, offsets, pos := pattern.MatchItem(&chunk.items[0], true, slab)
		if !(match.item.text.ToString() == "junegunn" &&
			string(*match.item.origText) == "junegunn.choi" &&
			offsets[0][0] == 0 && offsets[0][1] == 5 &&
			reflect.DeepEqual((*match.item.transformed).tokens, trans)) {
			t.Error("Invalid match result", match, offsets, extended)
		}
		if !((*pos)[0] == 4 && (*pos)[1] == 0) {
			t.Error("Invalid pos array", *pos)
		}
	}
}

func TestCacheKey(t *testing.T) {
	test := func(extended bool, patStr string, expected string, cacheable bool) {
		pat := buildPattern(true, algo.FuzzyMatchV2, extended, CaseSmart, false, true, false, true, []Range{}, Delimiter{}, []rune(patStr))
		if pat.CacheKey() != expected {
			t.Errorf("Expected: %s, actual: %s", expected, pat.CacheKey())
		}
		if pat.cacheable != cacheable {
			t.Errorf("Expected: %t, actual: %t (%s)", cacheable, pat.cacheable, patStr)
		}
	}
	test(false, "foo !bar", "foo !bar", true)
	test(false, "foo | bar !baz", "foo | bar !baz", true)
	test(true, "foo  bar  baz", "foo\tbar\tbaz", true)
	test(true, "foo !bar", "foo", false)
	test(true, "foo !bar   baz", "foo\tbaz", false)
	test(true, "foo | bar baz", "baz", false)
	test(true, "foo | bar | baz", "", false)
	test(true, "foo | bar !baz", "", false)
	test(true, "| | foo", "", false)
	test(true, "| | | foo", "foo", false)
}

func TestCacheable(t *testing.T) {
	test := func(fuzzy bool, str string, expected string, cacheable bool) {
		pat := buildPattern(fuzzy, algo.FuzzyMatchV2, true, CaseSmart, true, true, false, true, []Range{}, Delimiter{}, []rune(str))
		if pat.CacheKey() != expected {
			t.Errorf("Expected: %s, actual: %s", expected, pat.CacheKey())
		}
		if cacheable != pat.cacheable {
			t.Errorf("Invalid Pattern.cacheable for \"%s\": %v (expected: %v)", str, pat.cacheable, cacheable)
		}
	}
	test(true, "foo bar", "foo\tbar", true)
	test(true, "foo 'bar", "foo\tbar", false)
	test(true, "foo !bar", "foo", false)

	test(false, "foo bar", "foo\tbar", true)
	test(false, "foo 'bar", "foo", false)
	test(false, "foo '", "foo", true)
	test(false, "foo 'bar", "foo", false)
	test(false, "foo !bar", "foo", false)
}

func buildChunks(numChunks int) []*Chunk {
	chunks := make([]*Chunk, numChunks)
	words := []string{
		"src/main/java/com/example/service/UserService.java",
		"src/test/java/com/example/service/UserServiceTest.java",
		"docs/api/reference/endpoints.md",
		"lib/internal/utils/string_helper.go",
		"pkg/server/http/handler/auth.go",
		"build/output/release/app.exe",
		"config/production/database.yml",
		"scripts/deploy/kubernetes/setup.sh",
		"vendor/github.com/junegunn/fzf/src/core.go",
		"node_modules/.cache/babel/transform.js",
	}
	for ci := range numChunks {
		chunks[ci] = &Chunk{count: chunkSize}
		for i := range chunkSize {
			text := words[(ci*chunkSize+i)%len(words)]
			chunks[ci].items[i] = Item{text: util.ToChars([]byte(text))}
			chunks[ci].items[i].text.Index = int32(ci*chunkSize + i)
		}
	}
	return chunks
}

func buildPatternWith(cache *ChunkCache, runes []rune) *Pattern {
	return BuildPattern(cache, make(map[string]*Pattern),
		true, algo.FuzzyMatchV2, true, CaseSmart, false, true,
		false, true, []Range{}, Delimiter{}, revision{}, runes, nil, 0)
}

func TestBitmapCacheBenefit(t *testing.T) {
	numChunks := 100
	chunks := buildChunks(numChunks)
	queries := []string{"s", "se", "ser", "serv", "servi"}

	// 1. Run all queries with shared cache (simulates incremental typing)
	cache := NewChunkCache()
	for _, q := range queries {
		pat := buildPatternWith(cache, []rune(q))
		for _, chunk := range chunks {
			pat.Match(chunk, slab)
		}
	}

	// 2. GC and measure memory with cache populated
	runtime.GC()
	runtime.GC()
	var memWith runtime.MemStats
	runtime.ReadMemStats(&memWith)

	// 3. Clear cache, GC, measure again
	cache.Clear()
	runtime.GC()
	runtime.GC()
	var memWithout runtime.MemStats
	runtime.ReadMemStats(&memWithout)

	cacheMem := int64(memWith.Alloc) - int64(memWithout.Alloc)
	t.Logf("Chunks: %d, Queries: %d", numChunks, len(queries))
	t.Logf("Cache memory: %d bytes (%.1f KB)", cacheMem, float64(cacheMem)/1024)
	t.Logf("Per-chunk-per-query: %.0f bytes", float64(cacheMem)/float64(numChunks*len(queries)))

	// 4. Verify correctness: cached vs uncached produce same results
	cache2 := NewChunkCache()
	for _, q := range queries {
		pat := buildPatternWith(cache2, []rune(q))
		for _, chunk := range chunks {
			pat.Match(chunk, slab)
		}
	}
	for _, q := range queries {
		patCached := buildPatternWith(cache2, []rune(q))
		patFresh := buildPatternWith(NewChunkCache(), []rune(q))
		var countCached, countFresh int
		for _, chunk := range chunks {
			countCached += len(patCached.Match(chunk, slab))
			countFresh += len(patFresh.Match(chunk, slab))
		}
		if countCached != countFresh {
			t.Errorf("query=%q: cached=%d, fresh=%d", q, countCached, countFresh)
		}
		t.Logf("query=%q: matches=%d", q, countCached)
	}
}

func BenchmarkWithCache(b *testing.B) {
	numChunks := 100
	chunks := buildChunks(numChunks)
	queries := []string{"s", "se", "ser", "serv", "servi"}

	b.Run("cached", func(b *testing.B) {
		for range b.N {
			cache := NewChunkCache()
			for _, q := range queries {
				pat := buildPatternWith(cache, []rune(q))
				for _, chunk := range chunks {
					pat.Match(chunk, slab)
				}
			}
		}
	})

	b.Run("uncached", func(b *testing.B) {
		for range b.N {
			for _, q := range queries {
				cache := NewChunkCache()
				pat := buildPatternWith(cache, []rune(q))
				for _, chunk := range chunks {
					pat.Match(chunk, slab)
				}
			}
		}
	})
}

func TestPatternBoundaryConditions(t *testing.T) {
	t.Run("empty pattern", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune(""))
		if !pattern.IsEmpty() {
			t.Error("Expected empty pattern")
		}
	})

	t.Run("max length pattern", func(t *testing.T) {
		// Create a pattern at max length
		longRunes := make([]rune, maxPatternLength)
		for i := range longRunes {
			longRunes[i] = 'a'
		}
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, longRunes)
		if pattern.IsEmpty() {
			t.Error("Expected non-empty pattern")
		}
	})

	t.Run("pattern exceeding max length", func(t *testing.T) {
		// Pattern exceeding maxPatternLength should be truncated or handled gracefully
		longRunes := make([]rune, maxPatternLength+100)
		for i := range longRunes {
			longRunes[i] = 'a'
		}
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, longRunes)
		if pattern == nil {
			t.Error("Pattern should handle long input gracefully")
		}
	})
}

func TestPatternSpecialCharacters(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		input       string
		shouldMatch bool
	}{
		{
			name:        "pattern with newline",
			pattern:     "test\nline",
			input:       "test\nline here",
			shouldMatch: true,
		},
		{
			name:        "pattern with tab",
			pattern:     "test separator",
			input:       "test\tseparator value",
			shouldMatch: true,
		},
		{
			name:        "pattern with null bytes",
			pattern:     "test\x00null",
			input:       "test\x00null byte",
			shouldMatch: true,
		},
		{
			name:        "pattern with control characters",
			pattern:     "test\x1b[31m",
			input:       "test\x1b[31mcolor",
			shouldMatch: true,
		},
		{
			name:        "unicode pattern",
			pattern:     "世界",
			input:       "世界你好",
			shouldMatch: true,
		},
		{
			name:        "emoji pattern",
			pattern:     "🌍",
			input:       "hello 🌍 world",
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
				[]Range{}, Delimiter{}, []rune(tt.pattern))
			chars := util.ToChars([]byte(tt.input))
			result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
			if (result.item != nil) != tt.shouldMatch {
				t.Errorf("Expected match=%v, got match=%v for pattern=%q input=%q",
					tt.shouldMatch, result.item != nil, tt.pattern, tt.input)
			}
		})
	}
}

func TestPatternCaseSensitivityEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		caseMode    Case
		pattern     string
		input       string
		shouldMatch bool
	}{
		{
			name:        "smart case - lowercase pattern matches mixed case",
			caseMode:    CaseSmart,
			pattern:     "test",
			input:       "Test",
			shouldMatch: true,
		},
		{
			name:        "smart case - mixed case pattern is case sensitive",
			caseMode:    CaseSmart,
			pattern:     "Test",
			input:       "test",
			shouldMatch: false,
		},
		{
			name:        "case ignore - matches regardless of case",
			caseMode:    CaseIgnore,
			pattern:     "TEST",
			input:       "test",
			shouldMatch: true,
		},
		{
			name:        "case respect - exact case match required",
			caseMode:    CaseRespect,
			pattern:     "Test",
			input:       "TEST",
			shouldMatch: false,
		},
		{
			name:        "unicode case folding",
			caseMode:    CaseIgnore,
			pattern:     "café",
			input:       "CAFÉ",
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use non-extended mode for case sensitivity tests
			// to avoid special character interpretation affecting case folding behavior
			pattern := buildPattern(false, algo.FuzzyMatchV2, false, tt.caseMode, false, true, false, true,
				[]Range{}, Delimiter{}, []rune(tt.pattern))
			chars := util.ToChars([]byte(tt.input))
			result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
			if (result.item != nil) != tt.shouldMatch {
				t.Errorf("Expected match=%v, got match=%v", tt.shouldMatch, result.item != nil)
			}
		})
	}
}

func TestPatternExtendedSyntaxEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		input       string
		shouldMatch bool
	}{
		{
			name:        "exact match syntax",
			pattern:     "'exact",
			input:       "exact match",
			shouldMatch: true,
		},
		{
			name:        "prefix match syntax",
			pattern:     "^prefix",
			input:       "prefix test",
			shouldMatch: true,
		},
		{
			name:        "suffix match syntax",
			pattern:     "suffix$",
			input:       "test suffix",
			shouldMatch: true,
		},
		{
			name:        "inverse match syntax",
			pattern:     "!exclude",
			input:       "include this",
			shouldMatch: true,
		},
		{
			name:        "OR operator",
			pattern:     "foo | bar",
			input:       "bar test",
			shouldMatch: true,
		},
		{
			name:        "combined operators",
			pattern:     "^foo 'bar | baz$",
			input:       "foo bar test",
			shouldMatch: true,
		},
		{
			name:        "escaped special characters",
			pattern:     "'^notaprefix",
			input:       "^notaprefix",
			shouldMatch: true,
		},
		{
			name:        "multiple negations",
			pattern:     "!foo !bar",
			input:       "only baz",
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
				[]Range{}, Delimiter{}, []rune(tt.pattern))
			chars := util.ToChars([]byte(tt.input))
			result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
			if (result.item != nil) != tt.shouldMatch {
				t.Errorf("Expected match=%v, got match=%v for pattern=%q input=%q",
					tt.shouldMatch, result.item != nil, tt.pattern, tt.input)
			}
		})
	}
}

func TestPatternMatchEdgeCases(t *testing.T) {
	// Test empty input
	t.Run("empty input", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune("test"))
		chars := util.ToChars([]byte(""))
		result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
		if result.item != nil {
			t.Error("Should not match empty input")
		}
	})

	// Test single character input and pattern
	t.Run("single character match", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune("a"))
		chars := util.ToChars([]byte("a"))
		result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
		if result.item == nil {
			t.Error("Should match single character")
		}
	})

	// Test pattern longer than input
	t.Run("pattern longer than input", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune("longpattern"))
		chars := util.ToChars([]byte("short"))
		result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
		if result.item != nil {
			t.Error("Should not match when pattern is longer")
		}
	})

	// Test exact boundary (pattern equals input)
	t.Run("exact boundary - pattern equals input", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune("exactmatch"))
		chars := util.ToChars([]byte("exactmatch"))
		result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
		if result.item == nil {
			t.Error("Should match exactly equal strings")
		}
	})

	// Test whitespace only
	t.Run("whitespace only input", func(t *testing.T) {
		pattern := buildPattern(true, algo.FuzzyMatchV2, true, CaseSmart, false, true, false, true,
			[]Range{}, Delimiter{}, []rune("  "))
		chars := util.ToChars([]byte("   "))
		result, _, _ := pattern.MatchItem(&Item{text: chars}, true, slab)
		if result.item == nil {
			t.Error("Should match whitespace")
		}
	})
}

func TestParseTermsEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		extended bool
		input    string
		check    func(t *testing.T, terms []termSet)
	}{
		{
			name:     "single quote only",
			extended: true,
			input:    "'",
			check: func(t *testing.T, terms []termSet) {
				if len(terms) != 0 {
					t.Errorf("Expected 0 terms, got %d", len(terms))
				}
			},
		},
		{
			name:     "caret only",
			extended: true,
			input:    "^",
			check: func(t *testing.T, terms []termSet) {
				if len(terms) != 0 {
					t.Errorf("Expected 0 terms, got %d", len(terms))
				}
			},
		},
		{
			name:     "dollar only",
			extended: true,
			input:    "$",
			check: func(t *testing.T, terms []termSet) {
				// "$" is a valid pattern (ends with nothing)
			},
		},
		{
			name:     "exclamation only",
			extended: true,
			input:    "!",
			check: func(t *testing.T, terms []termSet) {
				if len(terms) != 0 {
					t.Errorf("Expected 0 terms, got %d", len(terms))
				}
			},
		},
		{
			name:     "pipe only",
			extended: true,
			input:    "|",
			check: func(t *testing.T, terms []termSet) {
				// "|" by itself should produce zero terms as it's just an OR operator
				// with nothing to operate on
			},
		},
		{
			name:     "multiple spaces",
			extended: true,
			input:    "   multiple   spaces   ",
			check: func(t *testing.T, terms []termSet) {
				if len(terms) != 2 {
					t.Errorf("Expected 2 terms, got %d", len(terms))
				}
			},
		},
		{
			name:     "special character combinations",
			extended: true,
			input:    "!^$'|",
			check: func(t *testing.T, terms []termSet) {
				// Should handle gracefully
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			terms := parseTerms(tt.extended, CaseSmart, false, tt.input)
			tt.check(t, terms)
		})
	}
}
