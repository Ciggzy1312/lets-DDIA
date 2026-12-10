package skiplist

import "math/rand/v2"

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
