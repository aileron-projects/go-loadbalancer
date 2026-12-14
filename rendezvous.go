package loadbalancer

import (
	"math"
	"slices"
	"sync"
)

// NewRendezvousHash returns a new instance of rendezvous hash load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [RendezvousHash].
func NewRendezvousHash[T Target](targets ...T) *RendezvousHash[T] {
	lb := &RendezvousHash[T]{}
	lb.Add(targets...)
	return lb
}

// RendezvousHash is a load balancer that uses rendezvous-hash algorithm.
// Rendezvous hashing is also known as Highest Random Weight (HRW) hashing.
// The load balancer considers both active status and weight of targets.
// For n targets, computational complexity is O(n).
//
// Algorithm:
//
//	Ti = T[i] = Target[i]
//	Wi = W[i] = Weight[i]
//	IDi = T[i].ID() = identifier of T[i]
//
//	function Get(key):
//	  maxScore <-- 0
//	  target <-- nil
//	  for i range {T0 ... Tn-1}:
//	    score <-- Wi / -log( Hash(key XOR Hash(IDi)) / MaxUint64 )
//	    if score > maxScore:
//	      maxScore <-- score
//	      target <-- Ti
//	  return target
//
//
//	              Select the target with max score.
//	                            ↓
//	  Calculate score  -------→ -------→ -------→ -------→ -------→ -------→
//	  Score  S[i] │  1.25  │  3.92  │   --   │   --   │  2.04  │  ....  │  1.95  │
//	┌─────────────┬────────┬────────┬────────┬────────┬────────┬────────┬────────┐
//	│ Target T[i] │   T0   │   T1   │   T2   │   T3   │   T4   │  ....  │  Tn-1  │
//	│ Weight W[i] │  W0=2  │  W1=3  │  W2=0  │  W3=1  │  W4=1  │  ....  │ Wn-1=2 │
//	│ Active      │  true  │  true  │  true  │ false  │  true  │  ....  │  true  │
//	└─────────────┴────────┴────────┴───┬────┴───┬────┴────────┴────────┴────────┘
//	                                    │        │
//	                                    │        └── Non-active target is ignored.
//	                                    └─────────── Target with 0 weight is ignored.
//
// References:
//   - https://en.wikipedia.org/wiki/Rendezvous_hashing
//   - https://en.wikipedia.org/wiki/Consistent_hashing
//   - https://en.wikipedia.org/wiki/Reservoir_sampling
//   - https://www.ietf.org/archive/id/draft-ietf-bess-weighted-hrw-00.html
//   - https://utopia.duth.gr/~pefraimi/research/data/2007EncOfAlg.pdf
//   - Weighted Random Sampling (2005; Efraimidis, Spirakis)
//   - Using Name-Based Mappings to Increase Hit Rates
//   - -> https://www.microsoft.com/en-us/research/wp-content/uploads/2017/02/HRW98.pdf
type RendezvousHash[T Target] struct {
	mu      sync.RWMutex
	targets []T
}

// Targets returns a copy of registered targets.
func (lb *RendezvousHash[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *RendezvousHash[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
}

// Remove removes targets with the given id.
func (lb *RendezvousHash[T]) Remove(id uint64) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for i := len(lb.targets) - 1; i >= 0; i-- {
		if lb.targets[i].ID() == id {
			lb.targets = slices.Delete(lb.targets, i, i+1)
		}
	}
}

// Get returns a target.
func (lb *RendezvousHash[T]) Get(key uint64) (t T, found bool) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	n := len(lb.targets)
	if n == 0 {
		return t, false
	}

	maxScore := math.Inf(-1)
	index := -1 // Target index of max score.
	for i, target := range lb.targets {
		w := float64(target.Weight())
		if !target.Active() || w == 0 {
			continue
		}
		// Combine the key and the ID with XOR, not multiplication.
		// Multiplication makes the score constant for ID=0 or key=0,
		// and causes collisions of keys for even IDs.
		uniform := float64(mix64(key^mix64(target.ID()))) / math.MaxUint64
		// Use Abs instead of negation because -math.Log(1) is -0
		// and w/-0 becomes -Inf. The score must be +Inf in that case.
		score := w / math.Abs(math.Log(uniform))
		if score > maxScore {
			maxScore = score
			index = i
		}
	}

	if index < 0 {
		return t, false
	}
	return lb.targets[index], true
}
