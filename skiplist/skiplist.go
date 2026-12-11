package skiplist

import (
	"iter"
	"math/rand/v2"
)

const (
	MaxLevel = 32   // max level cap of 32,  covers 2^64 elements
	P        = 0.25 // probability of increasing level 25%
)

type level[K any] struct {
	next *Node[K]
	span int // number of level-0 steps this pointer jumps over
}

type Node[K any] struct {
	key    K
	prev   *Node[K]   // level-0 backward pointer (nil for the first element)
	levels []level[K] // len(levels) is this node's height
}

func (n *Node[K]) Key() K { return n.key }

type SkipList[K any] struct {
	head   *Node[K]
	tail   *Node[K]
	length int
	level  int
	cmp    func(a, b K) int
	rng    func() float64
}

// New creates an empty list ordered by cmp, which must return a negative
// number if a < b, zero if a == b, and a positive number if a > b.
func New[K any](cmp func(a, b K) int) *SkipList[K] {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return NewWithRand(cmp, rng)
}

func NewWithRand[K any](cmp func(a, b K) int, rng *rand.Rand) *SkipList[K] {
	return &SkipList[K]{
		head:  &Node[K]{levels: make([]level[K], MaxLevel)},
		level: 1,
		cmp:   cmp,
		rng:   rand.Float64,
	}
}

func (sl *SkipList[K]) Len() int { return sl.length }

func (sl *SkipList[K]) randomLevel() int {
	lvl := 1
	for lvl < MaxLevel && sl.rng() < P {
		lvl++
	}
	return lvl
}

func (sl *SkipList[K]) SeekFunc(pred func(K) bool) *Node[K] {
	x := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].next != nil && !pred(x.levels[i].next.key) {
			x = x.levels[i].next
		}
	}

	return x.levels[0].next
}

func (sl *SkipList[K]) Seek(key K) *Node[K] {
	// find first node whose key is >= the given key
	return sl.SeekFunc(func(k K) bool {
		return sl.cmp(k, key) >= 0
	})
}

func (sl *SkipList[K]) Find(key K) *Node[K] {
	n := sl.Seek(key)

	// checks if node found is equal to key, if not return nil
	if n == nil || sl.cmp(n.key, key) != 0 {
		return nil
	}

	return n
}

func (sl *SkipList[K]) Insert(key K) bool {
	// update[i] = the last node at level i whose key is < key
	// rank[i] = number of nodes passed at level i before reaching update[i]
	// This is where the new node will be added after them at each level as per its height
	update := make([]*Node[K], MaxLevel)
	rank := make([]int, MaxLevel)

	x := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		// Carry forward the rank from the previous level
		if i < sl.level-1 {
			rank[i] = rank[i+1]
		}

		for x.levels[i].next != nil && sl.cmp(x.levels[i].next.key, key) < 0 {
			rank[i] += x.levels[i].span
			x = x.levels[i].next
		}
		update[i] = x
	}

	// if key already exists, don't insert it again
	if nx := update[0].levels[0].next; nx != nil && sl.cmp(nx.key, key) == 0 {
		return false
	}

	lvl := sl.randomLevel()
	if lvl > sl.level {
		for i := sl.level; i < lvl; i++ {
			rank[i] = 0
			update[i] = sl.head
			update[i].levels[i].span = sl.length
		}
		sl.level = lvl
	}

	// Create the node and add it into each levels
	n := &Node[K]{
		key:    key,
		levels: make([]level[K], lvl),
	}

	for i := 0; i < lvl; i++ {
		n.levels[i].next = update[i].levels[i].next
		update[i].levels[i].next = n

		distance := rank[0] - rank[i]
		n.levels[i].span = update[i].levels[i].span - distance
		update[i].levels[i].span = distance + 1
	}

	// levels above the new node level should have their span incremented by 1 since the new node is being added
	for i := lvl; i < sl.level; i++ {
		update[i].levels[i].span++
	}

	// Update the level-0 backward pointer and the tail.
	if update[0] != sl.head {
		n.prev = update[0]
	}

	if n.levels[0].next != nil {
		n.levels[0].next.prev = n
	} else {
		sl.tail = n
	}

	sl.length++
	return true
}

func (sl *SkipList[K]) Delete(key K) bool {
	// update[i] = the last node at level i whose key is < key.
	// These are the nodes whose next pointers may need to change.
	update := make([]*Node[K], MaxLevel)

	x := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].next != nil && sl.cmp(x.levels[i].next.key, key) < 0 {
			x = x.levels[i].next
		}

		update[i] = x
	}

	// Return false if the key is not found.
	n := update[0].levels[0].next
	if n == nil || sl.cmp(n.key, key) != 0 {
		return false
	}

	// Unlink n at every level where it appears.
	for i := 0; i < sl.level; i++ {
		if update[i].levels[i].next == n {
			update[i].levels[i].span += n.levels[i].span - 1
			update[i].levels[i].next = n.levels[i].next
		} else {
			update[i].levels[i].span--
		}
	}

	// Fix the level-0 backward pointer and the tail.
	if n.levels[0].next != nil {
		n.levels[0].next.prev = n.prev
	} else {
		sl.tail = n.prev
	}

	// Shrink the list's height if the top levels are now empty.
	for sl.level > 1 && sl.head.levels[sl.level-1].next == nil {
		sl.level--
	}

	sl.length--
	return true
}

func (n *Node[K]) Next() *Node[K] {
	return n.levels[0].next
}

func (n *Node[K]) Prev() *Node[K] {
	return n.prev
}

func (sl *SkipList[K]) Front() *Node[K] {
	return sl.head.levels[0].next
}

func (sl *SkipList[K]) Back() *Node[K] {
	return sl.tail
}

// Return iterable keys in ascending order.
func (sl *SkipList[K]) All() iter.Seq[K] {
	return func(yield func(K) bool) {
		for n := sl.Front(); n != nil; n = n.Next() {
			if !yield(n.key) {
				return
			}
		}
	}
}

// Return iterable keys in descending order.
func (sl *SkipList[K]) Backward() iter.Seq[K] {
	return func(yield func(K) bool) {
		for n := sl.Back(); n != nil; n = n.Prev() {
			if !yield(n.key) {
				return
			}
		}
	}
}

// Return iterable keys in ascending order starting from the first key >= start.
func (sl *SkipList[K]) AllFrom(start K) iter.Seq[K] {
	return func(yield func(K) bool) {
		for n := sl.Seek(start); n != nil; n = n.Next() {
			if !yield(n.key) {
				return
			}
		}
	}
}

// Rank returns the 0-based position of key in sorted order.
// ok is false if key is not in the list.
func (sl *SkipList[K]) Rank(key K) (rank int, ok bool) {
	x, traversed := sl.head, 0

	for i := sl.level - 1; i >= 0; i-- {
		// Move right till the next key is <= key
		for x.levels[i].next != nil && sl.cmp(x.levels[i].next.key, key) <= 0 {
			traversed += x.levels[i].span
			x = x.levels[i].next
		}

		// x is the last node <= key on this level. If it is the key, we're done.
		if x != sl.head && sl.cmp(x.key, key) == 0 {
			return traversed - 1, true
		}
	}

	return 0, false
}

// GetByRank returns the node at 0-based position rank,
// or nil if rank is out of range.
func (sl *SkipList[K]) GetByRank(rank int) *Node[K] {
	if rank < 0 || rank >= sl.length {
		return nil
	}

	target := rank + 1 // 1-based, so it lines up with spans
	x, traversed := sl.head, 0

	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].next != nil && traversed+x.levels[i].span <= target {
			traversed += x.levels[i].span
			x = x.levels[i].next
		}

		if traversed == target {
			return x
		}
	}

	return nil
}
