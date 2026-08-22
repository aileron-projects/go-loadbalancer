package loadbalancer_test

import (
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestRandom_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRandom[*MocTarget]()
	})
}

func TestRandomW_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRandomW[*MocTarget]()
	})
}

var randomTargets = map[string]struct {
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
			{name: "t0", id: 999000, weight: 1, active: false},
		},
	},
	"1 target, 0 weight": {
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
		},
	},
	"1 target, non-0 weight": {
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: true},
		},
	},
	"2 targets, 0 weight": {
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
			{name: "t1", id: 999111, weight: 0, active: true},
		},
	},
	"2 targets, non-0 weight": {
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
		},
	},
	"2 targets, equal weight": {
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 2, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
		},
	},
	"3 targets": {
		found: true,
		name:  "t2",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 3, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 1, active: true},
		},
	},
}

func TestRandom_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range randomTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewRandom(tc.targets...)
			lb.WithMaxRetry(1)
			tt, found := lb.Get(0)
			tester.AssertEqual(t, tc.found, found)
			if !tc.found {
				return
			}
			tester.AssertEqual(t, true, tt.Active())
		})
	}
}

func TestRandomW_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range randomTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewRandomW(tc.targets...)
			tt, found := lb.Get(0)
			tester.AssertEqual(t, tc.found, found)
			if !tc.found {
				return
			}
			tester.AssertEqual(t, true, tt.Active())
		})
	}
}

func TestRandom_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRandom[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		lb := loadbalancer.NewRandom(t0, t1)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t1", "t1", "t1", "t1"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		lb := loadbalancer.NewRandom(t0, t1)
		lb.Remove(1)
		tester.AssertDeepEqual(t, []*MocTarget{t0}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t0", "t0", "t0", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
}

func TestRandomW_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRandomW[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		lb := loadbalancer.NewRandomW(t0, t1)
		lb.Remove(0)
		tester.AssertDeepEqual(t, []*MocTarget{t1}, lb.Targets())
		history := []string{}
		want := []string{"t1", "t1", "t1", "t1", "t1"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 0, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 1, weight: 1, active: true}
		lb := loadbalancer.NewRandomW(t0, t1)
		lb.Remove(1)
		tester.AssertDeepEqual(t, []*MocTarget{t0}, lb.Targets())
		history := []string{}
		want := []string{"t0", "t0", "t0", "t0", "t0"}
		for range want {
			tt, found := lb.Get(0)
			history = append(history, tt.name)
			tester.AssertEqual(t, true, found)
		}
		tester.AssertDeepEqual(t, want, history)
	})
}
