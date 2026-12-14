package loadbalancer

import (
	"slices"
	"sync"
)

// NewJumpHash returns a new instance of jump hash load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [JumpHash].
func NewJumpHash[T Target](targets ...T) *JumpHash[T] {
	lb := &JumpHash[T]{}
	lb.Add(targets...)
	return lb
}

// JumpHash is the load balancer that uses jump hash algorithm.
// For n targets, computational complexity is O(log(n)).
// However, it attempts up to MaxRetry+1 times to find an active
// target with non-zero weight.
// Note that the load balancer may return false even if active targets
// with non-zero weight exist.
//
// Algorithm:
//
//	Ti = T[i] = Target[i]
//	Wi = W[i] = Weight[i]
//
//	function Get(key):
//	  for range {0 ... MaxRetry}:
//	    key <-- SplitMix64(key)
//	    index <-- JumpHash(key, n)
//	    if T[index] is not active:
//	      continue
//	    if W[index] == 0:
//	      continue
//	    return T[index]
//	  return nil
//
//
//	                    Select JumpHash(key, n).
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
//
// References:
//   - https://arxiv.org/abs/1406.2294
//   - https://arxiv.org/ftp/arxiv/papers/1406/1406.2294.pdf
//   - https://en.wikipedia.org/wiki/Consistent_hashing
type JumpHash[T Target] struct {
	mu       sync.RWMutex
	targets  []T
	maxRetry int // maxRetry is the maximum retry count.
}

// WithMaxRetry specifies maximum retry count.
// The load balancer returns first found target with active and non-zero weight.
// If zero or negative, no retries are applied.
func (lb *JumpHash[T]) WithMaxRetry(i int) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.maxRetry = max(0, i)
}

// Targets returns a copy of registered targets.
func (lb *JumpHash[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *JumpHash[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
}

// Remove removes targets with the given id.
func (lb *JumpHash[T]) Remove(id uint64) {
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

func (lb *JumpHash[T]) Get(key uint64) (t T, found bool) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	n := len(lb.targets)
	if n == 0 {
		return t, false
	}

	for range lb.maxRetry + 1 {
		key = mix64(key)
		i := jumpConsistentHash(key, n)
		tt := lb.targets[i]
		if tt.Active() && tt.Weight() > 0 {
			return tt, true
		}
	}
	return t, false
}

// jumpConsistentHash implements jump consistent hash.
// It returns a value in [0, num).
func jumpConsistentHash(key uint64, num int) int {
	b := -1 // b is less than num.
	j := 0  // j is less than num.
	for j < num {
		b = j
		key = key*2862933555777941757 + 1
		j = int(float64(b+1) * (float64(1<<31) / float64(key>>33+1)))
	}
	return b
}
