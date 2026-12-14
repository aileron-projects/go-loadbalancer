package loadbalancer

import (
	"math"
	"slices"
	"sync"
)

// NewMaglev returns a new instance of maglev hash load balancer.
// Targets can be added or removed after instantiation.
// See the comments on [Maglev].
func NewMaglev[T Target](targets ...T) *Maglev[T] {
	lb := &Maglev[T]{}
	lb.Add(targets...)
	return lb
}

// Maglev is a load balancer that uses the Maglev hashing algorithm.
// For n targets, lookup complexity is O(1).
// However, it may try up to MaxRetry+1 times to find an active,
// non-zero-weight target.
//
// Note: The load balancer may return false even when active and
// non-zero-weight targets exist.
//
// Target weights are evaluated only when the lookup table is rebuilt,
// and cannot be updated dynamically.
// Inactive targets are excluded from the table during reconstruction.
//
// Algorithm:
//   - See references for the original Maglev hashing design.
//
// References:
//   - https://research.google/pubs/maglev-a-fast-and-reliable-software-network-load-balancer/
//   - https://www.usenix.org/sites/default/files/conference/protected-files/nsdi16_slides_eisenbud.pdf
type Maglev[T Target] struct {
	mu       sync.RWMutex
	targets  []T
	table    []int // table is the lookup table.
	maxRetry int   // maxRetry is the maximum retry count.
	size     int   // size is the minimum lookup table size.
}

// WithMaxRetry specifies maximum retry count.
// The load balancer returns first found target with active and non-zero weight.
// If zero or negative, no retries are applied.
func (lb *Maglev[T]) WithMaxRetry(i int) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.maxRetry = max(0, i)
}

// WithMinimumTableSize specifies minimum lookup table size.
// The actual lookup table size will be adjusted based on the target weights.
func (lb *Maglev[T]) WithMinimumTableSize(i int) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.size = max(0, i)
	lb.updateTable()
}

// Targets returns a copy of registered targets.
func (lb *Maglev[T]) Targets() []T {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return slices.Clone(lb.targets)
}

// Add adds targets.
func (lb *Maglev[T]) Add(targets ...T) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, t := range targets {
		_ = t.ID() // Panic if nil.
	}
	lb.targets = append(lb.targets, targets...)
	lb.updateTable()
}

// Remove removes targets with the given id.
// The lookup table is rebuilt after removing the target.
func (lb *Maglev[T]) Remove(id uint64) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for i := len(lb.targets) - 1; i >= 0; i-- {
		if lb.targets[i].ID() == id {
			lb.targets = slices.Delete(lb.targets, i, i+1)
		}
	}
	lb.updateTable()
}

// updateTable updates lookup table.
func (lb *Maglev[T]) updateTable() {
	targets := make([]int, 0, len(lb.targets))
	sumWeight := 0
	for i, t := range lb.targets {
		if !t.Active() || t.Weight() == 0 {
			continue
		}
		targets = append(targets, i)
		sumWeight += int(t.Weight())
	}
	if len(targets) == 0 {
		clear(lb.table)
		lb.table = nil
		return
	}
	tableSize := genPrimeEuler(max(2*sumWeight, lb.size))

	offset := make([]int, len(targets))
	skip := make([]int, len(targets))
	for j, i := range targets {
		key := mix64(lb.targets[i].ID())
		offset[j] = int(key % uint64(tableSize))
		skip[j] = int(key%uint64(tableSize-1)) + 1
	}

	permTable := func(i, j int) int { // Permutation tables.
		return (offset[j] + skip[j]*i) % tableSize
	}
	lb.table = make([]int, tableSize) // Lookup table.
	for i := range tableSize {
		lb.table[i] = -1 // Initialize with -1 as non-filled marker.
	}

	// Fill the lookup table considering target weights.
	indexes := make([]int, len(targets))
	total := 0
loop:
	for range tableSize {
		for j, index := range targets {
			i := indexes[j]
			count := 0 // Assigned count.
			for i < tableSize {
				pos := permTable(i, j)
				if lb.table[pos] < 0 {
					lb.table[pos] = index
					count += 1
					total += 1
					if total >= tableSize {
						break loop
					}
					if count >= int(lb.targets[index].Weight()) {
						break
					}
				}
				i++
			}
			indexes[j] = i
		}
	}
}

// Get returns a target.
func (lb *Maglev[T]) Get(key uint64) (t T, found bool) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	if len(lb.table) == 0 {
		return t, false
	}

	for range lb.maxRetry + 1 {
		key = mix64(key)
		index := int(key % uint64(len(lb.table)))
		i := lb.table[index]
		tt := lb.targets[i]
		if tt.Active() && tt.Weight() > 0 {
			return tt, true
		}
	}
	return t, false
}

// genPrimeEuler returns a prime number greater than
// the given min value using Euler's prime-generating polynomials.
// The returned value is always greater than 3.
//
// See https://en.wikipedia.org/wiki/Lucky_numbers_of_Euler
//   - x*x + x + 41
//   - x*x - x + 41
func genPrimeEuler(min int) int {
	if min < 41 {
		for _, p := range []int{3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
			if min <= p {
				return p
			}
		}
	}
	var val int
	i := -1
	for {
		i++
		val = i*i + i + 41 // (i*i - i + 41)
		if val >= min {
			break
		}
	}
	for {
		if isPrime(val) {
			return val
		}
		i++
		val = i*i + i + 41 // Equal to i*i - i + 41
	}
}

// isPrime reports whether the given number is
// a prime number or not.
func isPrime(n int) bool {
	switch {
	case n <= 1:
		return false
	case n == 2:
		return true
	case n%2 == 0:
		return false
	}
	sqrt := int(math.Sqrt(float64(n)))
	for i := 3; i <= sqrt; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}
