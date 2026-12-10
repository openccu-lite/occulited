package replacemeta

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/hobbyquaker/occulited/internal/meta"
)

// moved is the replace attempts' channel of the last deleteService.
var moved chan result

type removal struct {
	iface, dev string
	n          int
	err        error
}

// deleteService is service() with a recorded DeleteDone and a settable clock.
func deleteService(t *testing.T, st Store) (*Service, chan removal, *[]func(), *time.Time) {
	t.Helper()
	s, done, timers := service(st, newDevices())
	moved = done
	removed := make(chan removal, 16)
	s.DeleteDone = func(iface, dev string, n int, err error) { removed <- removal{iface, dev, n, err} }
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, removed, timers, &now
}

func deleteObjects() map[string]*meta.Object {
	return map[string]*meta.Object{
		"BidCos-RF.OLD":     obj("Thermostat", nil, nil),
		"BidCos-RF.OLD:1":   obj("Thermostat Bad", []string{"room/bad"}, map[string]string{"logic": `{"x":1}`}),
		"BidCos-RF.OLD:2":   obj("Spare", nil, nil),
		"BidCos-RF.OLDER:1": obj("Another device", nil, nil),
		"HmIP-RF.OLD:1":     obj("Same address, other interface", nil, nil),
	}
}

func TestDeletedDeviceLosesItsObjects(t *testing.T) {
	st := store(t, deleteObjects())
	s, removed, timers, _ := deleteService(t, st)
	s.Devices("BidCos-RF", "deleted", []string{"OLD", "OLD:0", "OLD:1", "OLD:2"})
	if len(*timers) != 1 {
		t.Fatalf("%d timers: one per device, not per channel", len(*timers))
	}
	if len(st.Snapshot().Objects) != 5 {
		t.Fatal("removed before the grace")
	}
	(*timers)[0]()
	r := <-removed
	if r != (removal{"BidCos-RF", "OLD", 3, nil}) {
		t.Fatalf("%+v", r)
	}
	want := map[string]string{"BidCos-RF.OLDER:1": "Another device", "HmIP-RF.OLD:1": "Same address, other interface"}
	if got := names(st.Snapshot()); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestDeletedDeviceWithoutObjects(t *testing.T) {
	st := store(t, deleteObjects())
	s, removed, timers, _ := deleteService(t, st)
	s.Devices("BidCos-RF", "deleted", []string{"NONE:1", "", "NONE"})
	(*timers)[0]()
	if r := <-removed; r.n != 0 || r.err != nil || st.Revision() != 0 {
		t.Fatalf("%+v rev %d", r, st.Revision())
	}
}

func TestDeleteDroppedOnReplaceOrReannounce(t *testing.T) {
	for _, tc := range []struct {
		name string
		then func(s *Service)
	}{
		{"replaced after the delete", func(s *Service) { s.Devices("BidCos-RF", "replaced", []string{"OLD", "NEW"}) }},
		{"paired again", func(s *Service) { s.Devices("BidCos-RF", "new", []string{"OLD", "OLD:1"}) }},
		{"readded", func(s *Service) { s.Devices("BidCos-RF", "readded", []string{"OLD:1"}) }},
		{"deleted again", func(s *Service) { s.Devices("BidCos-RF", "deleted", []string{"OLD"}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := store(t, deleteObjects())
			s, removed, timers, _ := deleteService(t, st)
			s.Devices("BidCos-RF", "deleted", []string{"OLD"})
			first := (*timers)[0]
			tc.then(s)
			first()
			select {
			case r := <-removed:
				t.Fatalf("removed: %+v", r)
			case <-time.After(50 * time.Millisecond):
			}
			if _, ok := st.Snapshot().Objects["BidCos-RF.OLD:2"]; !ok && tc.name != "replaced after the delete" {
				t.Fatal("objects gone")
			}
		})
	}
}

func TestReplacedDeviceIsNotDeleted(t *testing.T) {
	st := store(t, deleteObjects())
	s, removed, timers, now := deleteService(t, st)
	s.Devices("BidCos-RF", "replaced", []string{"OLD", "NEW"})
	if r := wait(t, moved); r.err != nil {
		t.Fatal(r.err)
	}
	n := len(*timers)
	s.Devices("BidCos-RF", "deleted", []string{"OLD", "OLD:2"})
	if len(*timers) != n {
		t.Fatal("a delete scheduled for a device just replaced")
	}
	// Long after the replace, the address is an ordinary device again.
	*now = now.Add(ReplacedMemory + time.Second)
	s.Devices("BidCos-RF", "deleted", []string{"OLD"})
	if len(*timers) != n+1 {
		t.Fatalf("%d timers", len(*timers))
	}
	(*timers)[n]()
	if r := <-removed; r.dev != "OLD" || r.err != nil {
		t.Fatalf("%+v", r)
	}
}

func TestReplaceDuringTheGraceKeepsTheObjects(t *testing.T) {
	st := store(t, deleteObjects())
	s, removed, timers, _ := deleteService(t, st)
	s.Devices("BidCos-RF", "deleted", []string{"OLD"})
	del := (*timers)[0]
	// The replace's move runs in its own goroutine; the delete's timer fires while it waits.
	s.markReplaced("BidCos-RF", "OLD")
	del()
	select {
	case r := <-removed:
		t.Fatalf("removed: %+v", r)
	case <-time.After(50 * time.Millisecond):
	}
}

type bulkFailStore struct{ *meta.Store }

func (bulkFailStore) Bulk(*uint64, map[string]meta.ObjectPatch, []string) (uint64, bool, error) {
	return 0, false, errors.New("disk full")
}

func TestDeleteStoreRefusal(t *testing.T) {
	st := store(t, deleteObjects())
	s, removed, timers, _ := deleteService(t, bulkFailStore{st})
	s.Devices("BidCos-RF", "deleted", []string{"OLD"})
	(*timers)[0]()
	if r := <-removed; r.err == nil || r.n != 3 {
		t.Fatalf("%+v", r)
	}
}

func TestDeleteDefaults(t *testing.T) {
	st := store(t, deleteObjects())
	var mu sync.Mutex
	var grace time.Duration
	s := &Service{Store: st, AfterFunc: func(d time.Duration, f func()) *time.Timer {
		mu.Lock()
		grace = d
		mu.Unlock()
		return time.NewTimer(time.Hour)
	}}
	s.Devices("BidCos-RF", "deleted", []string{"OLD"})
	if grace != DefaultDeleteGrace {
		t.Fatalf("grace %v", grace)
	}
	if s.now().IsZero() {
		t.Fatal("no clock")
	}
	s.deleteDone("x", "y", 0, nil) // no DeleteDone: nothing to tell
}
