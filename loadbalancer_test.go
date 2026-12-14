package loadbalancer_test

import (
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

type MocTarget struct {
	name   string
	id     uint64
	weight uint16
	active bool
}

func (t *MocTarget) ID() uint64 {
	return t.id
}

func (t *MocTarget) Weight() uint16 {
	return t.weight
}

func (t *MocTarget) Active() bool {
	return t.active
}

func testAdd(t *testing.T, newLB func() loadbalancer.LoadBalancer[*MocTarget]) {
	t.Run("add none", func(t *testing.T) {
		lb := newLB()
		tester.AssertDeepEqual(t, nil, lb.Targets())
	})
	t.Run("add active", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0)
		tester.AssertDeepEqual(t, []*MocTarget{t0}, lb.Targets())
	})
	t.Run("add inactive", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: false}
		lb := newLB()
		lb.Add(t0)
		tester.AssertDeepEqual(t, []*MocTarget{t0}, lb.Targets())
	})
	t.Run("add 0 weight", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 0, active: true}
		lb := newLB()
		lb.Add(t0)
		tester.AssertDeepEqual(t, []*MocTarget{t0}, lb.Targets())
	})
	t.Run("add multiple", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 0, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 2, active: false}
		lb := newLB()
		lb.Add(t0, t1, t2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1, t2}, lb.Targets())
	})
	t.Run("add nil", func(t *testing.T) {
		_, panicked := tester.AssertPanic(t, func() {
			t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
			lb := newLB()
			lb.Add(t0, nil)
		})
		tester.AssertEqual(t, true, panicked)
	})
}

func testRemove(t *testing.T, newLB func() loadbalancer.LoadBalancer[*MocTarget]) {
	t.Run("empty", func(t *testing.T) {
		lb := newLB()
		lb.Remove(0)
		lb.Remove(1)
		tester.AssertDeepEqual(t, nil, lb.Targets())
	})
	t.Run("remove all", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{}, lb.Targets())
	})
	t.Run("remove all matched", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t0, t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{}, lb.Targets())
	})
	t.Run("remove all matched", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t0, t2, t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1, t2}, lb.Targets())
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1, t2}, lb.Targets())
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
	})
	t.Run("remove none", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(3)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1, t2}, lb.Targets())
	})
	t.Run("returned targets are a copy", func(t *testing.T) {
		testTargetsCopy(t, newLB)
	})
}

func testRemoveInPlace(t *testing.T, newLB func() loadbalancer.LoadBalancer[*MocTarget]) {
	t.Run("empty", func(t *testing.T) {
		lb := newLB()
		lb.Remove(0)
		lb.Remove(1)
		tester.AssertDeepEqual(t, nil, lb.Targets())
	})
	t.Run("remove all", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{}, lb.Targets())
	})
	t.Run("remove all matched", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t0, t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{}, lb.Targets())
	})
	t.Run("remove all matched", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t0, t2, t0)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t2, t1}, lb.Targets())
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t2, t1}, lb.Targets())
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
	})
	t.Run("remove none", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := newLB()
		lb.Add(t0, t1, t2)
		lb.Remove(3)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1, t2}, lb.Targets())
	})
	t.Run("returned targets are a copy", func(t *testing.T) {
		testTargetsCopy(t, newLB)
	})
}

// testTargetsCopy tests that Targets returns a copy of internal targets.
// Called from both testRemove and testRemoveInPlace.
func testTargetsCopy(t *testing.T, newLB func() loadbalancer.LoadBalancer[*MocTarget]) {
	t.Helper()
	t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
	t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
	lb := newLB()
	lb.Add(t0, t1)
	ts := lb.Targets()
	lb.Remove(0) // Must not affect the returned slice.
	tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, ts)
	ts[0] = nil // Must not affect the load balancer.
	tester.AssertDeepEqual(t, []*MocTarget{t1}, lb.Targets())
}
