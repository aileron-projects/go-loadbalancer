package loadbalancer

import (
	"math"
	"slices"
	"sync"
)

// NewDirectHash returns a new instance of direct hash load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [DirectHash].
func NewDirectHash[T Target](targets ...T) *DirectHash[T] {
	lb := &DirectHash[T]{}
	lb.Add(targets...)
	return lb
}

// NewDirectHashW returns a new instance of weighted direct hash load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [DirectHashW].
func NewDirectHashW[T Target](targets ...T) *DirectHashW[T] {
	lb := &DirectHashW[T]{}
	lb.Add(targets...)
	return lb
}

// DirectHash is a load balancer that uses a direct-hash algorithm.
// For n targets, the computational complexity is O(1).
// However, it attempts up to MaxRetry+1 times to find an active
// target with non-zero weight.
// Note that the load balancer may return false even if active targets
// with non-zero weight exist.
// A weighted variant of the direct-hash load balancer is available
// via [NewDirectHashW].
//
// Algorithm:
//
//	Ti = T[i] = Target[i]
//	Wi = W[i] = Weight[i]
//
//	function Get(key):
//	  for range {0 ... MaxRetry}:
//	    key <-- SplitMix64(key)
//	    index <-- key % n
//	    if T[index] is not active:
//	      continue
//	    if W[index] == 0:
//	      continue
//	    return T[index]
//	  return nil
//
//
//	                   Select SplitMix64(key)%n.
//	              Retry if active=false or weight=0.
//	                            ↓
//	┌─────────────┬────────┬────────┬────────┬────────┬────────┬────────┬────────┐
//	│ Target T[i] │   T0   │   T1   │   T2   │   T3   │   T4   │  ....  │  Tn-1  │
//	│ Weight W[i] │  W0=2  │  W1=3  │  W2=0  │  W3=1  │  W4=1  │  ....  │ Wn-1=2 │
//	│ Active      │  true  │  true  │  true  │ false  │  true  │  ....  │  true  │
//	└─────────────┴────────┴────────┴───┬────┴───┬────┴────────┴────────┴────────┘
//	                                    │        │
//	                                    │        └── Non-active target is ignored.
//	                                    └─────────── Target with 0 weight is ignored.
type DirectHash[T Target] struct {
	mu       sync.RWMutex
	targets  []T
	maxRetry int // maxRetry is the maximum retry count.
}

// WithMaxRetry specifies maximum retry count.
// The load balancer returns first found target with active and non-zero weight.
// If zero or negative, no retries are applied.
func (lb *DirectHash[T]) WithMaxRetry(i int) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.maxRetry = max(0, i)
}

// Targets returns a copy of registered targets.
func (lb *DirectHash[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *DirectHash[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
}

// Remove removes targets with the given id.
func (lb *DirectHash[T]) Remove(id uint64) {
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
func (lb *DirectHash[T]) Get(key uint64) (t T, found bool) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	n := len(lb.targets)
	if n == 0 {
		return t, false
	}

	for range lb.maxRetry + 1 {
		key = mix64(key)
		i := int(key % uint64(n))
		tt := lb.targets[i]
		if tt.Active() && tt.Weight() > 0 {
			return tt, true
		}
	}
	return t, false
}

// DirectHashW is a load balancer that uses a weighted direct-hash algorithm.
// For n targets, computational complexity is O(n).
// Non-weighted direct-hash load balancer is available with [NewDirectHash].
//
// Algorithm:
//
//	Ti = T[i] = Target[i]
//	Wi = W[i] = Weight[i]
//
//	function Get(key):
//	  maxScore <-- 0
//	  target <-- nil
//	  for i range {T0 ... Tn-1}:
//	    key <-- SplitMix64(key)
//	    score <-- Wi / -log( key/MaxUint64 )
//	    if score > maxScore:
//	      maxScore <-- score
//	      target <-- Ti
//	  return target
//
//
//	              Select the target with max score.
//	                            ↓
//	  Calculate scores -------→ -------→ -------→ -------→ -------→ -------→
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
//   - https://en.wikipedia.org/wiki/Reservoir_sampling
//   - https://utopia.duth.gr/~pefraimi/research/data/2007EncOfAlg.pdf
type DirectHashW[T Target] struct {
	mu      sync.RWMutex
	targets []T
}

// Targets returns a copy of registered targets.
func (lb *DirectHashW[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *DirectHashW[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
}

// Remove removes targets with the given id.
func (lb *DirectHashW[T]) Remove(id uint64) {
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
func (lb *DirectHashW[T]) Get(key uint64) (t T, found bool) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	n := len(lb.targets)
	if n == 0 {
		return t, false
	}

	maxScore := math.Inf(-1)
	index := -1 // Target index of max score.
	for i, tt := range lb.targets {
		w := tt.Weight()
		if !tt.Active() || w <= 0 {
			continue
		}
		key = mix64(key)
		// Use Abs instead of negation because -math.Log(1) is -0
		// and w/-0 becomes -Inf. The score must be +Inf in that case.
		score := float64(w) / math.Abs(math.Log(float64(key)/math.MaxUint64))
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
