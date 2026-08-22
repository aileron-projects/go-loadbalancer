package loadbalancer_test

import (
	"fmt"

	"github.com/aileron-projects/go-loadbalancer"
)

func ExamplePriority() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewPriority(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for range 100 {
		target, found := lb.Get(0)
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t3:100 total:100]
}

func ExampleBasicRoundRobin() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for range 1200 {
		target, found := lb.Get(0)
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:200 t2:400 t3:600 total:1200]
}

func ExampleRoundRobin() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewRoundRobin(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for range 1200 {
		target, found := lb.Get(0)
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:200 t2:400 t3:600 total:1200]
}

func ExampleRendezvousHash() {
	t0 := &MocTarget{name: "t0", id: 123, weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", id: 456, weight: 1, active: true}
	t2 := &MocTarget{name: "t2", id: 789, weight: 2, active: true}
	t3 := &MocTarget{name: "t3", id: 321, weight: 3, active: true}
	t4 := &MocTarget{name: "t4", id: 654, weight: 4, active: false} // Non-active
	lb := loadbalancer.NewRendezvousHash(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:201 t2:387 t3:612 total:1200]
}

func ExampleRandom() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewRandom(t0, t1, t2, t3, t4)
	lb.WithMaxRetry(1)

	count := map[string]int{}
	for range 1200 {
		target, found := lb.Get(0)
		if found {
			count["total"] += 1 // Total won't be 1200.
			count[target.name] += 1
		}
	}

	fmt.Println(count)
}

func ExampleRandomW() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewRandomW(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for range 1200 {
		target, found := lb.Get(0)
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
}

func ExampleDirectHash() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewDirectHash(t0, t1, t2, t3, t4)
	lb.WithMaxRetry(1)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1 // Total won't be 1200.
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:329 t2:319 t3:351 total:999]
}

func ExampleDirectHashW() {
	t0 := &MocTarget{name: "t0", weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", weight: 1, active: true}
	t2 := &MocTarget{name: "t2", weight: 2, active: true}
	t3 := &MocTarget{name: "t3", weight: 3, active: true}
	t4 := &MocTarget{name: "t4", weight: 4, active: false} // Non-active
	lb := loadbalancer.NewDirectHashW(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:199 t2:384 t3:617 total:1200]
}

func ExampleJumpHash() {
	t0 := &MocTarget{name: "t0", id: 123, weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", id: 456, weight: 1, active: true}
	t2 := &MocTarget{name: "t2", id: 789, weight: 2, active: true}
	t3 := &MocTarget{name: "t3", id: 123, weight: 3, active: true}
	t4 := &MocTarget{name: "t4", id: 926, weight: 4, active: false} // Non-active
	lb := loadbalancer.NewJumpHash(t0, t1, t2, t3, t4)
	lb.WithMaxRetry(1)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1 // Total won't be 1200.
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:324 t2:359 t3:326 total:1009]
}

func ExampleRingHash() {
	t0 := &MocTarget{name: "t0", id: 123, weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", id: 456, weight: 10, active: true}
	t2 := &MocTarget{name: "t2", id: 789, weight: 20, active: true}
	t3 := &MocTarget{name: "t3", id: 123, weight: 30, active: true}
	t4 := &MocTarget{name: "t4", id: 926, weight: 40, active: false} // Non-active
	lb := loadbalancer.NewRingHash(t0, t1, t2, t3, t4)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:171 t2:442 t3:587 total:1200]
}

func ExampleMaglev() {
	t0 := &MocTarget{name: "t0", id: 123, weight: 0, active: true} // 0 weight
	t1 := &MocTarget{name: "t1", id: 456, weight: 1, active: true}
	t2 := &MocTarget{name: "t2", id: 789, weight: 2, active: true}
	t3 := &MocTarget{name: "t3", id: 123, weight: 3, active: true}
	t4 := &MocTarget{name: "t4", id: 926, weight: 4, active: false} // Non-active
	lb := loadbalancer.NewMaglev(t0, t1, t2, t3, t4)
	lb.WithMinimumTableSize(111)
	lb.WithMaxRetry(1)

	count := map[string]int{}
	for i := range 1200 {
		target, found := lb.Get(uint64(i+1) * 0x9e3779b97f4a7c15) // Give a very simple hash.
		if found {
			count["total"] += 1
			count[target.name] += 1
		}
	}

	fmt.Println(count)
	// Output:
	// map[t1:209 t2:410 t3:581 total:1200]
}
