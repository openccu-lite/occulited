package replacemeta

// occulited task 237: a device deleted at its interface (deleteDevices: the user deleted it, in
// homematic-manager, lite-addon-devices or the CCU's way) takes its metadata objects along - the
// device's and its channels': name, rooms, functions, every namespace. A device paired again later
// starts without a name, as a new one. A replaced device is the exception: its objects move to the
// new address (Devices "replaced", task 226), and an interface process may report the old device
// deleted before or after its replaceDevice. So a delete waits DeleteGrace and is dropped when a
// replaceDevice names the device as the old one in that time, or when the device is announced again
// (newDevices, readdedDevice); the objects of a device replaced in the last ReplacedMemory - the
// channels the new device lacks, which stay orphaned at the old address - are left alone.

import (
	"strings"
	"time"
)

// DefaultDeleteGrace is how long a deleted device's objects wait before they are removed.
var DefaultDeleteGrace = 30 * time.Second

// ReplacedMemory is how long a replaced device's old address is kept from a delete.
var ReplacedMemory = 10 * time.Minute

type deletion struct {
	timer *time.Timer
}

// deviceOf is a device's address for a device's or a channel's.
func deviceOf(address string) string {
	if i := strings.IndexByte(address, ':'); i >= 0 {
		return address[:i]
	}
	return address
}

// scheduleDelete starts the grace of every device the deleteDevices names.
func (s *Service) scheduleDelete(iface string, addresses []string) {
	grace := s.DeleteGrace
	if grace == 0 {
		grace = DefaultDeleteGrace
	}
	after := s.AfterFunc
	if after == nil {
		after = time.AfterFunc
	}
	seen := map[string]bool{}
	for _, a := range addresses {
		dev := deviceOf(a)
		if dev == "" || seen[dev] {
			continue
		}
		seen[dev] = true
		key := iface + "/" + dev
		s.mu.Lock()
		if s.recentlyReplaced(key) {
			s.mu.Unlock()
			continue
		}
		if s.deletes == nil {
			s.deletes = map[string]*deletion{}
		}
		if prev := s.deletes[key]; prev != nil && prev.timer != nil {
			prev.timer.Stop()
		}
		d := &deletion{}
		s.deletes[key] = d
		s.mu.Unlock()
		iface, dev := iface, dev
		t := after(grace, func() { s.removeDevice(iface, dev, d) })
		s.mu.Lock()
		d.timer = t
		s.mu.Unlock()
	}
}

// recentlyReplaced: key (iface/device) was the old device of a replacement within ReplacedMemory,
// or one waits to be moved. s.mu held.
func (s *Service) recentlyReplaced(key string) bool {
	if s.pending[key] != nil {
		return true
	}
	at, ok := s.replaced[key]
	if ok && s.now().Sub(at) > ReplacedMemory {
		delete(s.replaced, key)
		return false
	}
	return ok
}

// cancelDelete drops a waiting delete of iface's device (replaced, announced again).
func (s *Service) cancelDelete(iface, dev string) {
	key := iface + "/" + dev
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.deletes[key]; d != nil {
		if d.timer != nil {
			d.timer.Stop()
		}
		delete(s.deletes, key)
	}
}

// markReplaced remembers old as replaced and drops its waiting delete.
func (s *Service) markReplaced(iface, old string) {
	s.cancelDelete(iface, old)
	s.mu.Lock()
	if s.replaced == nil {
		s.replaced = map[string]time.Time{}
	}
	s.replaced[iface+"/"+old] = s.now()
	s.mu.Unlock()
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// removeDevice removes the objects of iface's device and its channels, when d is still the
// device's waiting delete.
func (s *Service) removeDevice(iface, dev string, d *deletion) {
	key := iface + "/" + dev
	s.mu.Lock()
	current := s.deletes[key] == d
	if current {
		delete(s.deletes, key)
	}
	replaced := s.recentlyReplaced(key)
	s.mu.Unlock()
	if !current || replaced {
		return
	}
	ref := iface + "." + dev
	var refs []string
	for r := range s.Store.Snapshot().Objects {
		if r == ref || strings.HasPrefix(r, ref+":") {
			refs = append(refs, r)
		}
	}
	if len(refs) == 0 {
		s.deleteDone(iface, dev, 0, nil)
		return
	}
	_, _, err := s.Store.Bulk(nil, nil, refs)
	if err != nil {
		s.log().Warn("deleted device: its metadata could not be removed", "interface", iface, "device", dev, "err", err)
	} else {
		s.log().Info("deleted device: its metadata removed", "interface", iface, "device", dev, "objects", len(refs))
	}
	s.deleteDone(iface, dev, len(refs), err)
}

func (s *Service) deleteDone(iface, dev string, n int, err error) {
	if s.DeleteDone != nil {
		s.DeleteDone(iface, dev, n, err)
	}
}
