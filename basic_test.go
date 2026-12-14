package loadbalancer_test

import (
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestBasicRoundRobin_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewBasicRoundRobin[*MocTarget]()
	})
}

func TestBasicRoundRobin_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewBasicRoundRobin[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 3, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1, t2}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t1", "t2", "t1", "t1", "t2"}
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
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		lb.Remove(1)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t2}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t0", "t2", "t0", "t0", "t2"}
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
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t1", "t1", "t0", "t1", "t1"}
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
		lb := loadbalancer.NewBasicRoundRobin(t2, t0, t2, t2, t2, t1, t2, t2)
		lb.Remove(2)
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t1", "t1", "t0", "t1", "t1"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove i<current", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 2, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		_, _ = lb.Get(0) // Current index is 0.
		_, _ = lb.Get(0) // Current index is 1.
		lb.Remove(0)     // Remove index 0.
		tester.AssertDeepEqual(t, []*MocTarget{t1, t2}, lb.Targets())
		history := []string{}
		want := []string{"t2", "t2", "t1"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove i=current", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 1, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		_, _ = lb.Get(0) // Current index is 0.
		_, _ = lb.Get(0) // Current index is 1.
		lb.Remove(1)     // Remove index 1.
		tester.AssertDeepEqual(t, []*MocTarget{t0, t2}, lb.Targets())
		history := []string{}
		want := []string{"t2", "t0", "t2", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove i>current", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 2, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		_, _ = lb.Get(0) // Current index is 0.
		lb.Remove(2)     // Remove index 2.
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t0", "t1", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove i=current at the end", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		t2 := &MocTarget{name: "t2", id: 2, weight: 2, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1, t2)
		_, _ = lb.Get(0) // Current index is 0.
		_, _ = lb.Get(0) // Current index is 1.
		_, _ = lb.Get(0) // Current index is 2.
		lb.Remove(2)     // Remove index 1.
		tester.AssertDeepEqual(t, []*MocTarget{t0, t1}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t1", "t0", "t1"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
}

var basicTargets = map[string]struct {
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
		names: []string{"t0", "t1", "t1", "t0", "t1", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"2 targets, equal weight": {
		found: true,
		names: []string{"t0", "t0", "t1", "t1", "t0", "t0", "t1", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
		},
	},
	"3 targets, weights 321": {
		found: true,
		names: []string{"t0", "t0", "t0", "t1", "t1", "t2"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 3, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 231": {
		found: true,
		names: []string{"t0", "t0", "t1", "t1", "t1", "t2"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 2, active: true},
			{name: "t1", id: 1, weight: 3, active: true},
			{name: "t2", id: 2, weight: 1, active: true},
		},
	},
	"3 targets, weights 123": {
		found: true,
		names: []string{"t0", "t1", "t1", "t2", "t2", "t2"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: true},
		},
	},
	"3 targets, contains inactive": {
		found: true,
		names: []string{"t0", "t1", "t1", "t0", "t1", "t1"},
		targets: []*MocTarget{
			{name: "t0", id: 0, weight: 1, active: true},
			{name: "t1", id: 1, weight: 2, active: true},
			{name: "t2", id: 2, weight: 3, active: false},
		},
	},
}

func TestBasicRoundRobin_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range basicTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewBasicRoundRobin(tc.targets...)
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
				tester.AssertEqual(t, true, tt.Active())
			}
			tester.AssertDeepEqual(t, tc.names, history)
		})
	}

	t.Run("weight changed to 0", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 2, active: true}
		lb := loadbalancer.NewBasicRoundRobin(t0, t1)
		tt, _ := lb.Get(0)
		tester.AssertEqual(t, "t0", tt.name)
		t0.weight = 0 // t0 still has remaining weight in the load balancer.
		for range 3 {
			tt, found := lb.Get(0)
			tester.AssertEqual(t, true, found)
			tester.AssertEqual(t, "t1", tt.name)
		}
	})
}
