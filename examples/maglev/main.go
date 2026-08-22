package main

import (
	"fmt"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-loadbalancer/examples"
)

func main() {
	t1 := examples.NewTarget(1, 1, true)
	t2 := examples.NewTarget(2, 2, true)
	t3 := examples.NewTarget(3, 2, true)
	t4 := examples.NewTarget(4, 0, true)  // 0 weight
	t5 := examples.NewTarget(5, 1, false) // inactive
	lb := loadbalancer.NewMaglev(t1, t2, t3, t4, t5)
	lb.WithMaxRetry(2)
	lb.WithMinimumTableSize(1024)

	result := map[string]int{}
	for i := range 100 {
		t, found := lb.Get(uint64(i))
		if !found {
			result["not-found"] += 1 // not found
		} else {
			result[t.String()] += 1
		}
	}
	fmt.Println(result) // Output result.
}
