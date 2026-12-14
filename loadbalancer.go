package loadbalancer

var (
	_ LoadBalancer[Target] = &BasicRoundRobin[Target]{}
	_ LoadBalancer[Target] = &DirectHash[Target]{}
	_ LoadBalancer[Target] = &DirectHashW[Target]{}
	_ LoadBalancer[Target] = &JumpHash[Target]{}
	_ LoadBalancer[Target] = &Maglev[Target]{}
	_ LoadBalancer[Target] = &Priority[Target]{}
	_ LoadBalancer[Target] = &Random[Target]{}
	_ LoadBalancer[Target] = &RandomW[Target]{}
	_ LoadBalancer[Target] = &RendezvousHash[Target]{}
	_ LoadBalancer[Target] = &RingHash[Target]{}
	_ LoadBalancer[Target] = &RoundRobin[Target]{}
)

// Target is the interface for load balance targets.
type Target interface {
	// ID returns the identifier of the target.
	// Hash-based load balancers use the IDs.
	// ID must be safe for concurrent call.
	ID() uint64
	// Active reports whether the target is active or not.
	// Whether the returned value is used depends on the load balancer.
	// Active must be safe for concurrent call.
	Active() bool
	// Weight returns the target's weight, or priority.
	// Whether the returned value is used depends on the load balancer.
	// Weight must be safe for concurrent call.
	Weight() uint16
}

// LoadBalancer is the interface of load balancers.
type LoadBalancer[T Target] interface {
	// Targets returns all registered targets.
	// Targets is safe for concurrent call.
	Targets() (targets []T)
	// Add adds targets to the load balancer.
	// Add is safe for concurrent call.
	Add(targets ...T)
	// Remove removes targets with given id.
	// Remove is safe for concurrent call.
	Remove(id uint64)
	// Get returns a target.
	// hint should be given if the load balancer requires it.
	// Get is safe for concurrent call.
	Get(hint uint64) (t T, found bool)
}

// mix64 returns a pseudo-random number.
// It is based on the SplitMix64 algorithm.
// mix64 is called from some load balancers.
//
// References:
//   - https://arxiv.org/abs/1805.01407
//   - https://en.wikipedia.org/wiki/Xorshift
//   - https://rosettacode.org/wiki/Pseudo-random_numbers/Splitmix64
//   - https://rosettacode.org/wiki/Pseudo-random_numbers/Xorshift_star
//   - https://en.wikipedia.org/wiki/Universal_hashing
func mix64(z uint64) uint64 {
	z = z + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
