package loadbalancer

import (
	"slices"
	"sync"
)

// NewPriority returns a new instance of priority-based load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [Priority].
func NewPriority[T Target](targets ...T) *Priority[T] {
	lb := &Priority[T]{}
	lb.Add(targets...)
	return lb
}

// Priority is a load balancer that uses a priority-based algorithm.
// It is a very simple algorithm that selects a target with the maximum
// priority, or the maximum weight.
// The load balancer considers both active status and weight of targets.
// For n targets, computational complexity is O(n).
// Note that the actual algorithm is improved to load balance, using round-robin,
// the targets that share the maximum weight.
//
// Algorithm:
//
//	Ti = T[i] = Target[i]
//	Wi = W[i] = Weight[i]
//
//	function Get():
//	  maxWeight <-- 0
//	  index <-- -1
//	  for i range {T0 ... Tn-1}:
//	    if Wi > maxWeight:
//	      maxWeight <-- Wi
//	      index <-- i
//	  return T[index]
//
//
//	              Select the target with max weight.
//	              Targets with the same weight are selected in round-robin order.
//	                            ↓
//	┌─────────────┬────────┬────────┬────────┬────────┬────────┬────────┬────────┐
//	│ Target T[i] │   T0   │   T1   │   T2   │   T3   │   T4   │  ....  │  Tn-1  │
//	│ Weight W[i] │  W0=2  │  W1=3  │  W2=0  │  W3=1  │  W4=1  │  ....  │ Wn-1=2 │
//	│ Active      │  true  │  true  │  true  │ false  │  true  │  ....  │  true  │
//	└─────────────┴────────┴────────┴───┬────┴───┬────┴────────┴────────┴────────┘
//	                                    │        │
//	                                    │        └── Non-active target is ignored.
//	                                    └─────────── Target with 0 weight is ignored.
type Priority[T Target] struct {
	mu      sync.RWMutex
	targets []T
	nextIdx int // nextIdx is the index where the next Get starts searching.
}

// Targets returns a copy of registered targets.
func (lb *Priority[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *Priority[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
}

// Remove removes targets with the given id.
func (lb *Priority[T]) Remove(id uint64) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for i := len(lb.targets) - 1; i >= 0; i-- {
		if lb.targets[i].ID() == id {
			last := len(lb.targets) - 1
			lb.targets[i] = lb.targets[last]
			lb.targets = lb.targets[:last]
		}
	}
}

// Get returns a target.
func (lb *Priority[T]) Get(_ uint64) (t T, found bool) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	n := len(lb.targets)
	maxWeight := uint16(0)
	idx := lb.nextIdx
	next := 0
	for range n {
		if idx >= n {
			idx = 0
		}
		target := lb.targets[idx]
		idx++
		w := target.Weight()
		if !target.Active() || w == 0 {
			continue
		}
		found = true
		if w > maxWeight {
			maxWeight = w
			t = target
			next = idx // idx already points to the next of the target.
		}
	}
	if found {
		lb.nextIdx = next
	}
	return t, found
}
