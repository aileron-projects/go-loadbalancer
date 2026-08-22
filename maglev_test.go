package loadbalancer_test

import (
	"math"
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestMaglev_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewMaglev[*MocTarget]()
	})
}

var maglevTargets = map[string]struct {
	key     uint64
	found   bool
	name    string
	targets []*MocTarget
}{
	"0 target": {
		key:   123,
		found: false,
	},
	"1 target, inactive": {
		key:   123,
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: false},
		},
	},
	"1 target, 0 weight": {
		key:   123,
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
		},
	},
	"1 target, non-0 weight": {
		key:   123,
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: true},
		},
	},
	"2 targets, 0 weight": {
		key:   123,
		found: false,
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
			{name: "t1", id: 999111, weight: 0, active: true},
		},
	},
	"2 targets, non-0 weight": {
		key:   123,
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
		},
	},
	"2 targets, equal weight": {
		key:   123,
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 2, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
		},
	},
	"3 targets, key12345": {
		key:   12345,
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 3, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 1, active: true},
		},
	},
	"3 targets, key1234567": {
		key:   1234567,
		found: true,
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 3, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 1, active: true},
		},
	},
	"3 targets, contains inactive": {
		key:   12345,
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 1, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 3, active: false},
		},
	},
	"max key": {
		key:   uint64(math.MaxUint64),
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
			{name: "t1", id: 999111, weight: 1, active: true},
		},
	},
	"zero key": {
		key:   uint64(0),
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 0, active: true},
			{name: "t1", id: 999111, weight: 1, active: true},
		},
	},
}

func TestMaglev_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range maglevTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewMaglev(tc.targets...)
			tt, found := lb.Get(tc.key)
			tester.AssertEqual(t, tc.found, found)
			if !tc.found {
				return
			}
			tester.AssertEqual(t, tc.name, tt.name)
			tester.AssertEqual(t, true, tt.Active())
		})
	}
}

func TestMaglev_Get_stateChanges(t *testing.T) {
	t.Parallel()
	t0 := &MocTarget{name: "t0", id: 999000, weight: 3, active: true}
	t1 := &MocTarget{name: "t1", id: 999111, weight: 2, active: true}
	t2 := &MocTarget{name: "t2", id: 999222, weight: 1, active: true}
	lb := loadbalancer.NewMaglev(t0, t1, t2)
	tt, found := lb.Get(12345)
	tester.AssertEqual(t, true, found)
	tester.AssertEqual(t, "t1", tt.name)
	lb.Remove(999111)
	tt, found = lb.Get(12345)
	tester.AssertEqual(t, true, found)
	tester.AssertEqual(t, "t0", tt.name)
}

func TestMaglev_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewMaglev[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 3, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 1, active: true}
		lb := loadbalancer.NewMaglev(t0, t1, t2)
		tt, found := lb.Get(1234)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t0", tt.name)
		lb.Remove(999000)
		tt, found = lb.Get(1234)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
	t.Run("remove middle", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 3, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 1, active: true}
		lb := loadbalancer.NewMaglev(t0, t1, t2)
		tt, found := lb.Get(12345678)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
		lb.Remove(999111)
		tt, found = lb.Get(12345678)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t0", tt.name)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 3, active: true}
		lb := loadbalancer.NewRingHash(t0, t1, t2)
		tt, found := lb.Get(123456)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t2", tt.name)
		lb.Remove(999222)
		tt, found = lb.Get(123456)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
}
