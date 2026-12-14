package loadbalancer_test

import (
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestPriority_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewPriority[*MocTarget]()
	})
}

var priTargets = map[string]struct {
	found   bool
	name    string
	targets []*MocTarget
}{
	"0 target": {
		found: false,
	},
	"1 target, inactive": {
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: false},
		},
	},
	"1 target, 0 weight": {
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 0, active: true},
		},
	},
	"1 target, non-0 weight": {
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
		},
	},
	"2 targets, 0 weight": {
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 0, active: true},
			{name: "t1", id: 1, weight: 0, active: true},
		},
	},
	"2 targets, non-0 weight": {
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"2 targets, equal weight": {
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"3 targets, weights 321": {
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 3, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 231": {
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 3, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 123": {
		found: true,
		name:  "t2",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: true},
		},
	},
	"3 targets, contains inactive": {
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: false},
		},
	},
}

func TestPriority_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range priTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewPriority(tc.targets...)
			tt, found := lb.Get(0)
			tester.AssertEqual(t, tc.found, found)
			if !tc.found {
				return
			}
			tester.AssertEqual(t, tc.name, tt.name)
		})
	}

	t.Run("same max weight targets are selected in round-robin order", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 2, active: true}
		t3 := &MocTarget{name: "t3", id: 3, weight: 2, active: true}
		lb := loadbalancer.NewPriority(t0, t1, t2, t3)
		// The 4th Get checks wrapping around to the first target.
		want := []string{"t0", "t2", "t3", "t0"}
		history := []string{}
		for range want {
			tt, found := lb.Get(0)
			tester.AssertEqual(t, true, found)
			history = append(history, tt.name)
		}
		tester.AssertDeepEqual(t, want, history)
	})
}

func TestPriority_Remove(t *testing.T) {
	t.Parallel()
	testRemoveInPlace(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewPriority[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 3, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewPriority(t0, t1, t2)
		lb.Remove(0)
		tt, found := lb.Get(0)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
	t.Run("remove middle", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 3, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewPriority(t0, t1, t2)
		lb.Remove(1)
		tt, found := lb.Get(0)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t0", tt.name)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 3, active: true}
		lb := loadbalancer.NewPriority(t0, t1, t2)
		lb.Remove(2)
		tt, found := lb.Get(0)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
}
