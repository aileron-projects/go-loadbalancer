package loadbalancer_test

import (
	"math"
	"testing"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-tester"
)

func TestRendezvousHash_Add(t *testing.T) {
	t.Parallel()
	testAdd(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRendezvousHash[*MocTarget]()
	})
}

var rendezvousTargets = map[string]struct {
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
		name:  "t0",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 3, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 1, active: true},
		},
	},
	"3 targets, key1234567": {
		key:   1234567,
		found: true,
		name:  "t2",
		targets: []*MocTarget{
			{name: "t0", id: 999000, weight: 3, active: true},
			{name: "t1", id: 999111, weight: 2, active: true},
			{name: "t2", id: 999222, weight: 1, active: true},
		},
	},
	"3 targets, contains inactive": {
		key:   12345,
		found: true,
		name:  "t0",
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
	// mix64(0x31628af67b2131ab) == MaxUint64.
	// The uniform value becomes 1.0 for t1 (key*ID == key) and its score must be +Inf, not -Inf.
	"max hash value": {
		key:   0x31628af67b2131ab,
		found: true,
		name:  "t1",
		targets: []*MocTarget{
			{name: "t0", id: 2, weight: 1, active: false},
			{name: "t1", id: 1, weight: 1, active: true},
		},
	},
}

func TestRendezvousHash_Get(t *testing.T) {
	t.Parallel()
	for name, tc := range rendezvousTargets {
		t.Run(name, func(t *testing.T) {
			lb := loadbalancer.NewRendezvousHash(tc.targets...)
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

func TestRendezvousHash_Remove(t *testing.T) {
	t.Parallel()
	testRemove(t, func() loadbalancer.LoadBalancer[*MocTarget] {
		return loadbalancer.NewRendezvousHash[*MocTarget]()
	})
	t.Run("remove first", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 3, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 1, active: true}
		lb := loadbalancer.NewRendezvousHash(t0, t1, t2)
		tt, found := lb.Get(12345)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t0", tt.name)
		lb.Remove(999000)
		tt, found = lb.Get(12345)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
	t.Run("remove middle", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 2, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 3, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 1, active: true}
		lb := loadbalancer.NewRendezvousHash(t0, t1, t2)
		tt, found := lb.Get(123456)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
		lb.Remove(999111)
		tt, found = lb.Get(123456)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t0", tt.name)
	})
	t.Run("remove last", func(t *testing.T) {
		t0 := &MocTarget{name: "t0", id: 999000, weight: 1, active: true}
		t1 := &MocTarget{name: "t1", id: 999111, weight: 2, active: true}
		t2 := &MocTarget{name: "t2", id: 999222, weight: 3, active: true}
		lb := loadbalancer.NewRendezvousHash(t0, t1, t2)
		tt, found := lb.Get(12345680)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t2", tt.name)
		lb.Remove(999222)
		tt, found = lb.Get(12345680)
		tester.AssertEqual(t, true, found)
		tester.AssertEqual(t, "t1", tt.name)
	})
}
