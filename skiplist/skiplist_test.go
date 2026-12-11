package skiplist

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// ---------- helpers ----------

// check verifies every structural invariant by recomputing it from scratch.
func (sl *SkipList[K]) check(t *testing.T) {
	t.Helper()

	// Level 0: count, ordering, prev pointers, tail. Record each node's position.
	pos := map[*Node[K]]int{sl.head: 0}
	var prev *Node[K]
	count := 0
	for n := sl.head.levels[0].next; n != nil; n = n.levels[0].next {
		count++
		pos[n] = count
		if n.prev != prev {
			t.Fatalf("position %d: wrong prev pointer", count)
		}
		if prev != nil && sl.cmp(prev.key, n.key) >= 0 {
			t.Fatalf("position %d: keys out of order", count)
		}
		prev = n
	}
	if count != sl.length {
		t.Fatalf("length=%d but level 0 has %d nodes", sl.length, count)
	}
	if sl.tail != prev {
		t.Fatalf("tail does not point at the last node")
	}

	// Every level in use: each span equals the true distance it covers.
	if sl.level < 1 || sl.level > MaxLevel {
		t.Fatalf("level=%d out of range", sl.level)
	}
	for i := 0; i < sl.level; i++ {
		x := sl.head
		for {
			nx := x.levels[i].next
			want := sl.length - pos[x] // nil next: nodes remaining
			if nx != nil {
				if len(nx.levels) <= i {
					t.Fatalf("level %d points at a node of height %d", i, len(nx.levels))
				}
				want = pos[nx] - pos[x]
			}
			if x.levels[i].span != want {
				t.Fatalf("level %d at position %d: span=%d want %d", i, pos[x], x.levels[i].span, want)
			}
			if nx == nil {
				break
			}
			x = nx
		}
	}

	// Levels above sl.level must be empty, and the top used level must not be.
	for i := sl.level; i < MaxLevel; i++ {
		if sl.head.levels[i].next != nil {
			t.Fatalf("head has a pointer at unused level %d", i)
		}
	}
	if sl.level > 1 && sl.head.levels[sl.level-1].next == nil {
		t.Fatalf("top level %d is empty but level was not shrunk", sl.level)
	}
}

// fixedHeights makes randomLevel return the given heights, in order,
// then height 1 forever. Plug it into sl.rng.
func fixedHeights(hs ...int) func() float64 {
	var queue []float64
	for _, h := range hs {
		for i := 1; i < h; i++ {
			queue = append(queue, 0) // 0 < P: promote
		}
		queue = append(queue, 0.99) // 0.99 >= P: stop
	}
	return func() float64 {
		if len(queue) == 0 {
			return 0.99
		}
		v := queue[0]
		queue = queue[1:]
		return v
	}
}

// compareWithRef checks the list against a sorted, de-duplicated slice.
func compareWithRef(t *testing.T, sl *SkipList[int], ref []int) {
	t.Helper()

	if sl.Len() != len(ref) {
		t.Fatalf("Len=%d want %d", sl.Len(), len(ref))
	}
	if got := slices.Collect(sl.All()); !slices.Equal(got, ref) {
		t.Fatalf("All()=%v want %v", got, ref)
	}
	rev := slices.Clone(ref)
	slices.Reverse(rev)
	if got := slices.Collect(sl.Backward()); !slices.Equal(got, rev) {
		t.Fatalf("Backward()=%v want %v", got, rev)
	}

	for i, v := range ref {
		if r, ok := sl.Rank(v); !ok || r != i {
			t.Fatalf("Rank(%d)=%d,%v want %d,true", v, r, ok, i)
		}
		n := sl.GetByRank(i)
		if n == nil || n.Key() != v {
			t.Fatalf("GetByRank(%d) wrong", i)
		}
		if sl.Find(v) == nil {
			t.Fatalf("Find(%d)=nil", v)
		}
	}
	if sl.GetByRank(-1) != nil || sl.GetByRank(len(ref)) != nil {
		t.Fatal("GetByRank out of range should be nil")
	}

	// Seek and Rank for values that may or may not be present.
	for probe := -1; probe <= 301; probe++ {
		idx, found := slices.BinarySearch(ref, probe)
		n := sl.Seek(probe)
		if idx == len(ref) {
			if n != nil {
				t.Fatalf("Seek(%d) should be nil", probe)
			}
		} else if n == nil || n.Key() != ref[idx] {
			t.Fatalf("Seek(%d) wrong, want %d", probe, ref[idx])
		}
		if _, ok := sl.Rank(probe); ok != found {
			t.Fatalf("Rank(%d) ok=%v want %v", probe, ok, found)
		}
		if (sl.Find(probe) != nil) != found {
			t.Fatalf("Find(%d) presence mismatch", probe)
		}
	}
}

func newSeeded(seed uint64) *SkipList[int] {
	return NewWithRand(cmp.Compare[int], rand.New(rand.NewPCG(seed, seed*7+1)))
}

// ---------- edge cases ----------

func TestEmpty(t *testing.T) {
	sl := newSeeded(1)
	sl.check(t)

	if sl.Len() != 0 || sl.Front() != nil || sl.Back() != nil {
		t.Fatal("empty list should have no elements")
	}
	if sl.Seek(5) != nil || sl.Find(5) != nil {
		t.Fatal("Seek/Find on empty list should be nil")
	}
	if _, ok := sl.Rank(5); ok {
		t.Fatal("Rank on empty list should be !ok")
	}
	if sl.GetByRank(0) != nil {
		t.Fatal("GetByRank(0) on empty list should be nil")
	}
	if sl.Delete(5) {
		t.Fatal("Delete on empty list should be false")
	}
	for range sl.All() {
		t.Fatal("All() on empty list should yield nothing")
	}
	for range sl.Backward() {
		t.Fatal("Backward() on empty list should yield nothing")
	}
}

func TestSingleElement(t *testing.T) {
	sl := newSeeded(1)
	if !sl.Insert(7) {
		t.Fatal("first insert should succeed")
	}
	sl.check(t)

	if sl.Front() != sl.Back() || sl.Front().Key() != 7 {
		t.Fatal("front and back should be the single node")
	}
	if sl.Front().Prev() != nil || sl.Front().Next() != nil {
		t.Fatal("single node should have no neighbours")
	}
	if r, ok := sl.Rank(7); !ok || r != 0 {
		t.Fatalf("Rank(7)=%d,%v", r, ok)
	}

	if !sl.Delete(7) {
		t.Fatal("delete should succeed")
	}
	sl.check(t)
	if sl.Len() != 0 || sl.tail != nil || sl.level != 1 {
		t.Fatal("list should return to the empty state")
	}
}

func TestDuplicateInsert(t *testing.T) {
	sl := newSeeded(1)
	sl.Insert(1)
	sl.Insert(2)
	if sl.Insert(2) {
		t.Fatal("duplicate insert should return false")
	}
	if sl.Len() != 2 {
		t.Fatalf("Len=%d want 2", sl.Len())
	}
	sl.check(t)
}

func TestDeleteFirstLastMiddleMissing(t *testing.T) {
	sl := newSeeded(1)
	for _, v := range []int{10, 20, 30, 40, 50} {
		sl.Insert(v)
	}

	steps := []struct {
		del  int
		want bool
	}{{30, true}, {30, false}, {99, false}, {10, true}, {50, true}}
	for _, s := range steps {
		if got := sl.Delete(s.del); got != s.want {
			t.Fatalf("Delete(%d)=%v want %v", s.del, got, s.want)
		}
		sl.check(t)
	}
	if got := slices.Collect(sl.All()); !slices.Equal(got, []int{20, 40}) {
		t.Fatalf("got %v want [20 40]", got)
	}
	if sl.Front().Key() != 20 || sl.Back().Key() != 40 {
		t.Fatal("front/back wrong after deletes")
	}
}

func TestSeekFuncMonotonePredicate(t *testing.T) {
	sl := newSeeded(1)
	for _, v := range []int{10, 20, 30, 40} {
		sl.Insert(v)
	}
	// "first key > 20" (an exclusive bound, which Seek alone cannot express)
	n := sl.SeekFunc(func(k int) bool { return k > 20 })
	if n == nil || n.Key() != 30 {
		t.Fatal("SeekFunc(k > 20) should return 30")
	}
	if sl.SeekFunc(func(k int) bool { return k > 40 }) != nil {
		t.Fatal("SeekFunc past the end should be nil")
	}
	if n := sl.SeekFunc(func(int) bool { return true }); n == nil || n.Key() != 10 {
		t.Fatal("always-true predicate should return the first node")
	}
}

func TestAscendingAndDescendingInserts(t *testing.T) {
	for name, order := range map[string]func(i int) int{
		"ascending":  func(i int) int { return i },
		"descending": func(i int) int { return 499 - i },
	} {
		t.Run(name, func(t *testing.T) {
			sl := newSeeded(3)
			var ref []int
			for i := 0; i < 500; i++ {
				sl.Insert(order(i))
				if i%25 == 0 {
					sl.check(t)
				}
			}
			for i := 0; i < 500; i++ {
				ref = append(ref, i)
			}
			sl.check(t)
			compareWithRef(t, sl, ref)
		})
	}
}

// ---------- forced shapes ----------

func TestForcedHeights(t *testing.T) {
	sl := newSeeded(1)
	sl.rng = fixedHeights(1, 3, 5) // 10 -> h1, 20 -> h3, 5 -> h5

	sl.Insert(10)
	sl.check(t)
	if sl.level != 1 {
		t.Fatalf("level=%d want 1", sl.level)
	}

	sl.Insert(20)
	sl.check(t)
	if sl.level != 3 || len(sl.Find(20).levels) != 3 {
		t.Fatalf("level=%d want 3", sl.level)
	}

	// Taller than the whole list, and inserted at the front.
	sl.Insert(5)
	sl.check(t)
	if sl.level != 5 || len(sl.Find(5).levels) != 5 {
		t.Fatalf("level=%d want 5", sl.level)
	}

	// Removing the tallest node shrinks the list to the next tallest.
	sl.Delete(5)
	sl.check(t)
	if sl.level != 3 {
		t.Fatalf("level=%d want 3 after deleting the tallest", sl.level)
	}

	sl.Delete(20)
	sl.check(t)
	if sl.level != 1 {
		t.Fatalf("level=%d want 1", sl.level)
	}
}

func TestAllNodesSameHeight(t *testing.T) {
	// Worst case for the span arithmetic: every node reaches every level.
	sl := newSeeded(1)
	sl.rng = fixedHeights(4, 4, 4, 4, 4, 4)
	for _, v := range []int{30, 10, 20, 60, 50, 40} {
		sl.Insert(v)
		sl.check(t)
	}
	for _, v := range []int{30, 10, 60} {
		sl.Delete(v)
		sl.check(t)
	}
}

// ---------- randomized ----------

func TestRandomAgainstSortedSlice(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		sl := newSeeded(seed)
		r := rand.New(rand.NewPCG(seed+100, 9))
		var ref []int

		for step := 0; step < 4000; step++ {
			k := r.IntN(300) // small range, so duplicates and misses are common
			idx, found := slices.BinarySearch(ref, k)

			if r.IntN(100) < 55 {
				if got := sl.Insert(k); got == found {
					t.Fatalf("seed %d: Insert(%d)=%v but present=%v", seed, k, got, found)
				}
				if !found {
					ref = slices.Insert(ref, idx, k)
				}
			} else {
				if got := sl.Delete(k); got != found {
					t.Fatalf("seed %d: Delete(%d)=%v but present=%v", seed, k, got, found)
				}
				if found {
					ref = slices.Delete(ref, idx, idx+1)
				}
			}

			sl.check(t) // invariants after EVERY operation
			if step%250 == 0 {
				compareWithRef(t, sl, ref)
			}
		}
		compareWithRef(t, sl, ref)
	}
}

func TestDrainInRandomOrder(t *testing.T) {
	sl := newSeeded(9)
	r := rand.New(rand.NewPCG(5, 6))

	keys := r.Perm(1000)
	for _, k := range keys {
		sl.Insert(k)
	}
	sl.check(t)

	r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for i, k := range keys {
		if !sl.Delete(k) {
			t.Fatalf("Delete(%d) failed", k)
		}
		if i%20 == 0 {
			sl.check(t)
		}
	}
	sl.check(t)

	if sl.Len() != 0 || sl.tail != nil || sl.level != 1 || sl.head.levels[0].next != nil {
		t.Fatal("list should be back to its initial state")
	}
}

func TestRankGetByRankRoundTrip(t *testing.T) {
	sl := newSeeded(2)
	r := rand.New(rand.NewPCG(7, 8))
	for i := 0; i < 2000; i++ {
		sl.Insert(r.IntN(100000))
	}
	for i := 0; i < sl.Len(); i++ {
		n := sl.GetByRank(i)
		if n == nil {
			t.Fatalf("GetByRank(%d)=nil", i)
		}
		if got, ok := sl.Rank(n.Key()); !ok || got != i {
			t.Fatalf("Rank(GetByRank(%d))=%d,%v", i, got, ok)
		}
	}
}

// ---------- composite keys (what the sorted set will use) ----------

type entry struct {
	score  float64
	member string
}

func cmpEntry(a, b entry) int {
	return cmp.Or(cmp.Compare(a.score, b.score), strings.Compare(a.member, b.member))
}

func TestCompositeKeyOrdering(t *testing.T) {
	sl := New(cmpEntry)
	in := []entry{{2, "b"}, {1, "z"}, {2, "a"}, {1, "a"}, {3, "x"}}
	for _, e := range in {
		if !sl.Insert(e) {
			t.Fatalf("Insert(%v) failed", e)
		}
	}
	sl.check(t)

	want := []entry{{1, "a"}, {1, "z"}, {2, "a"}, {2, "b"}, {3, "x"}}
	if got := slices.Collect(sl.All()); !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// Same score, different member: distinct keys.
	if r, ok := sl.Rank(entry{2, "b"}); !ok || r != 3 {
		t.Fatalf("Rank=%d,%v want 3,true", r, ok)
	}
	// Exclusive score bound via SeekFunc: first entry with score > 1.
	if n := sl.SeekFunc(func(e entry) bool { return e.score > 1 }); n == nil || n.Key() != (entry{2, "a"}) {
		t.Fatal("exclusive score seek wrong")
	}
}

// ---------- benchmarks ----------

const benchN = 100_000

func prefilled() (*SkipList[int], []int) {
	sl := New(cmp.Compare[int])
	r := rand.New(rand.NewPCG(1, 2))
	keys := r.Perm(benchN)
	for _, k := range keys {
		sl.Insert(k)
	}
	return sl, keys
}

func BenchmarkInsert(b *testing.B) {
	sl := New(cmp.Compare[int])
	r := rand.New(rand.NewPCG(1, 2))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Insert(r.Int())
	}
}

func BenchmarkFind(b *testing.B) {
	sl, keys := prefilled()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Find(keys[i%benchN])
	}
}

func BenchmarkRank(b *testing.B) {
	sl, keys := prefilled()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Rank(keys[i%benchN])
	}
}

func BenchmarkGetByRank(b *testing.B) {
	sl, _ := prefilled()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.GetByRank(i % benchN)
	}
}

// Baseline: a sorted slice. Lookups are fast; inserts pay an O(n) copy.
func BenchmarkSortedSliceInsert(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 2))
	ref := make([]int, 0, benchN)
	for i := 0; i < benchN; i++ {
		k := r.Int()
		idx, _ := slices.BinarySearch(ref, k)
		ref = slices.Insert(ref, idx, k)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k := r.Int()
		idx, _ := slices.BinarySearch(ref, k)
		ref = slices.Insert(ref, idx, k)
	}
}
