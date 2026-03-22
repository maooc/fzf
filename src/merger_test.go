package fzf

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/junegunn/fzf/src/util"
)

func assert(t *testing.T, cond bool, msg ...string) {
	if !cond {
		t.Error(msg)
	}
}

func randResult() Result {
	str := fmt.Sprintf("%d", rand.Uint32())
	chars := util.ToChars([]byte(str))
	chars.Index = rand.Int31()
	return Result{item: &Item{text: chars}}
}

func TestEmptyMerger(t *testing.T) {
	r := revision{}
	assert(t, EmptyMerger(r).Length() == 0, "Not empty")
	assert(t, EmptyMerger(r).count == 0, "Invalid count")
	assert(t, len(EmptyMerger(r).lists) == 0, "Invalid lists")
	assert(t, len(EmptyMerger(r).merged) == 0, "Invalid merged list")
}

func buildLists(partiallySorted bool) ([][]Result, []Result) {
	numLists := 4
	lists := make([][]Result, numLists)
	cnt := 0
	for i := range numLists {
		numResults := rand.Int() % 20
		cnt += numResults
		lists[i] = make([]Result, numResults)
		for j := range numResults {
			item := randResult()
			lists[i][j] = item
		}
		if partiallySorted {
			sort.Sort(ByRelevance(lists[i]))
		}
	}
	items := []Result{}
	for _, list := range lists {
		items = append(items, list...)
	}
	return lists, items
}

func TestMergerUnsorted(t *testing.T) {
	lists, _ := buildLists(false)

	// Sort each list by index to simulate real worker behavior
	// (workers process chunks in ascending order via nextChunk.Add(1))
	for _, list := range lists {
		sort.Slice(list, func(i, j int) bool {
			return list[i].item.Index() < list[j].item.Index()
		})
	}
	items := []Result{}
	for _, list := range lists {
		items = append(items, list...)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].item.Index() < items[j].item.Index()
	})
	cnt := len(items)

	// Not sorted: items in ascending index order
	mg := NewMerger(nil, lists, false, false, revision{}, 0, 0)
	assert(t, cnt == mg.Length(), "Invalid Length")
	for i := range cnt {
		assert(t, items[i] == mg.Get(i), "Invalid Get")
	}
}

func TestMergerSorted(t *testing.T) {
	lists, items := buildLists(true)
	cnt := len(items)

	// Sorted sorted order
	mg := NewMerger(nil, lists, true, false, revision{}, 0, 0)
	assert(t, cnt == mg.Length(), "Invalid Length")
	sort.Sort(ByRelevance(items))
	for i := range cnt {
		if items[i] != mg.Get(i) {
			t.Error("Not sorted", items[i], mg.Get(i))
		}
	}

	// Inverse order
	mg2 := NewMerger(nil, lists, true, false, revision{}, 0, 0)
	for i := cnt - 1; i >= 0; i-- {
		if items[i] != mg2.Get(i) {
			t.Error("Not sorted", items[i], mg2.Get(i))
		}
	}
}

func TestPassMerger(t *testing.T) {
	chunks := make([]*Chunk, 2)
	for i := range chunks {
		chunks[i] = &Chunk{count: 0}
	}

	for i := 0; i < 5; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[0].items[chunks[0].count] = item
		chunks[0].count++
	}
	for i := 5; i < 10; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[1].items[chunks[1].count] = item
		chunks[1].count++
	}

	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, false, revision{}, 0)
	assert(t, mg.Length() == 10, "Length should be 10")
	assert(t, mg.pass == true, "Should be pass merger")

	for i := 0; i < 10; i++ {
		result := mg.Get(i)
		if result.item.Index() != int32(i) {
			t.Errorf("Expected index %d, got %d", i, result.item.Index())
		}
	}
}

func TestPassMergerTac(t *testing.T) {
	chunks := make([]*Chunk, 1)
	chunks[0] = &Chunk{count: 0}

	for i := 0; i < 5; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[0].items[chunks[0].count] = item
		chunks[0].count++
	}

	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, true, revision{}, 0)
	assert(t, mg.Length() == 5, "Length should be 5")

	for i := 0; i < 5; i++ {
		result := mg.Get(i)
		expectedIndex := int32(4 - i)
		if result.item.Index() != expectedIndex {
			t.Errorf("TAC: Expected index %d, got %d", expectedIndex, result.item.Index())
		}
	}
}

func TestPassMergerWithStartIndex(t *testing.T) {
	chunks := make([]*Chunk, 1)
	chunks[0] = &Chunk{count: 0}

	for i := 0; i < 10; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[0].items[chunks[0].count] = item
		chunks[0].count++
	}

	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, false, revision{}, 3)
	assert(t, mg.Length() == 7, "Length should be 7 (10-3)")

	for i := 0; i < 7; i++ {
		result := mg.Get(i)
		expectedIndex := int32(i + 3)
		if result.item.Index() != expectedIndex {
			t.Errorf("Expected index %d, got %d", expectedIndex, result.item.Index())
		}
	}
}

func TestMergerFindIndex(t *testing.T) {
	lists, _ := buildLists(true)
	for _, list := range lists {
		sort.Sort(ByRelevance(list))
	}

	mg := NewMerger(nil, lists, true, false, revision{}, 0, 0)

	for i := 0; i < mg.Length(); i++ {
		result := mg.Get(i)
		foundIdx := mg.FindIndex(result.item.Index())
		if foundIdx != i {
			t.Errorf("FindIndex: expected %d, got %d for item %d", i, foundIdx, result.item.Index())
		}
	}

	notFound := mg.FindIndex(999999)
	if notFound != -1 {
		t.Errorf("FindIndex for non-existent item should return -1, got %d", notFound)
	}
}

func TestPassMergerFindIndex(t *testing.T) {
	chunks := make([]*Chunk, 1)
	chunks[0] = &Chunk{count: 0}

	for i := 0; i < 5; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[0].items[chunks[0].count] = item
		chunks[0].count++
	}

	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, false, revision{}, 0)

	for i := 0; i < 5; i++ {
		foundIdx := mg.FindIndex(int32(i))
		if foundIdx != i {
			t.Errorf("PassMerger FindIndex: expected %d, got %d", i, foundIdx)
		}
	}
}

func TestPassMergerFindIndexTac(t *testing.T) {
	chunks := make([]*Chunk, 1)
	chunks[0] = &Chunk{count: 0}

	for i := 0; i < 5; i++ {
		item := Item{text: util.ToChars([]byte(fmt.Sprintf("item%d", i)))}
		item.text.Index = int32(i)
		chunks[0].items[chunks[0].count] = item
		chunks[0].count++
	}

	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, true, revision{}, 0)

	for i := 0; i < 5; i++ {
		foundIdx := mg.FindIndex(int32(i))
		expected := 4 - i
		if foundIdx != expected {
			t.Errorf("PassMerger TAC FindIndex: expected %d, got %d", expected, foundIdx)
		}
	}
}

func TestMergerToMap(t *testing.T) {
	lists, _ := buildLists(true)
	for _, list := range lists {
		sort.Sort(ByRelevance(list))
	}

	mg := NewMerger(nil, lists, true, false, revision{}, 0, 0)
	m := mg.ToMap()

	if len(m) != mg.Length() {
		t.Errorf("ToMap length mismatch: %d vs %d", len(m), mg.Length())
	}

	for i := 0; i < mg.Length(); i++ {
		result := mg.Get(i)
		if m[result.Index()] != result {
			t.Errorf("ToMap missing item at index %d", result.Index())
		}
	}
}

func TestMergerFirst(t *testing.T) {
	lists, _ := buildLists(true)
	for _, list := range lists {
		sort.Sort(ByRelevance(list))
	}

	mg := NewMerger(nil, lists, true, false, revision{}, 0, 0)
	first := mg.First()
	if first != mg.Get(0) {
		t.Error("First should return Get(0)")
	}

	mgTac := NewMerger(nil, lists, false, true, revision{}, 0, 0)
	firstTac := mgTac.First()
	if firstTac != mgTac.Get(mgTac.Length()-1) {
		t.Error("First with TAC should return Get(length-1)")
	}
}

func TestMergerRevision(t *testing.T) {
	rev := revision{major: 1, minor: 2}
	mg := NewMerger(nil, [][]Result{}, false, false, rev, 0, 0)

	if mg.Revision() != rev {
		t.Error("Revision mismatch")
	}
}

func TestEmptyPassMerger(t *testing.T) {
	chunks := make([]*Chunk, 0)
	chunkPtr := &chunks

	mg := PassMerger(chunkPtr, false, revision{}, 0)
	assert(t, mg.Length() == 0, "Empty PassMerger should have length 0")
}
