package loadbalancer_test

import (
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestRoundRobin_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRoundRobin[*MocTarget]()
	})
}

var rrTargets = map[string]struct {
	found   bool
	names   []string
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
		names: []string{"t0", "t0", "t0"},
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
		names: []string{"t1", "t0", "t1", "t1", "t0", "t1", "t1", "t0"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"2 targets, equal weight": {
		found: true,
		names: []string{"t0", "t1", "t0", "t1", "t0", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"3 targets, weights 321": {
		found: true,
		names: []string{"t0", "t1", "t0", "t2", "t1", "t0"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 3, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 231": {
		found: true,
		names: []string{"t1", "t0", "t1", "t2", "t0", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 3, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 123": {
		found: true,
		names: []string{"t2", "t1", "t0", "t2", "t1", "t2"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: true},
		},
	},
	"3 targets, contains inactive": {
		found: true,
		names: []string{"t1", "t0", "t1", "t1", "t0", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: false},
		},
	},
}

func TestRoundRobin_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range rrTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewRoundRobin(tc.targets...)
			if !tc.found {
				_, found := lb.Get(0)
				tester.AssertEqual(t, tc.found, found)
				return
			}
			history := []string{}
			for range tc.names {
				tt, found := lb.Get(0)
				history = append(history, tt.name)
				tester.AssertEqual(t, tc.found, found)
				tester.AssertEqual(t, true, found)
			}
			tester.AssertDeepEqual(t, tc.names, history)
		})
	}

	// getN calls Get n times and returns the names of returned targets.
	getN := func(t *testing.T, lb *loadbalancer.RoundRobin[*MocTarget], n int) []string {
		t.Helper()
		history := []string{}
		for range n {
			tt, found := lb.Get(0)
			tester.AssertEqual(t, true, found)
			history = append(history, tt.name)
		}
		return history
	}

	// Current weights become [-1 -1 2] after getting t0 and t1.
	// t2 holds a positive current weight in the following cases.
	t.Run("inactivated target with positive current weight", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewRoundRobin(t0, t1, t2)
		tester.AssertDeepEqual(t, []string{"t0", "t1"}, getN(t, lb, 2))
		t0.active = false
		t2.active = false
		tester.AssertDeepEqual(t, []string{"t1", "t1", "t1"}, getN(t, lb, 3))
	})
	t.Run("zero weighted target with positive current weight", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewRoundRobin(t0, t1, t2)
		tester.AssertDeepEqual(t, []string{"t0", "t1"}, getN(t, lb, 2))
		t0.weight = 0
		t2.weight = 0
		tester.AssertDeepEqual(t, []string{"t1", "t1", "t1"}, getN(t, lb, 3))
	})
}

func TestRoundRobin_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRoundRobin[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 3, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewRoundRobin(t0, t1, t2)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1, t2}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t2", "t1", "t1", "t2"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove middle", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 3, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewRoundRobin(t0, t1, t2)
		lb.Remove(1)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t2}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t2", "t0", "t0", "t2"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 3, active: true}
		lb := loadbalancer.NewRoundRobin(t0, t1, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t0", "t1", "t1", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove multiple", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 3, active: true}
		lb := loadbalancer.NewRoundRobin(t2, t0, t2, t2, t2, t1, t2, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t0", "t1", "t1", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
}
