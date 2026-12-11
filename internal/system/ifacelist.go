package system

import (
	"os"
	"strings"

	"github.com/hobbyquaker/occulited/internal/addoniface"
	"github.com/hobbyquaker/occulited/internal/radio"
)

// D-128 (occulited task 244): InterfacesList.xml holds only the radio interfaces hmipserver must
// reach - BidCos-RF and HmIP-RF, and the template's VirtualDevices, which hmipserver's BidCos
// dispatcher leaves out. hmipserver is the file's only reader on openccu-lite and calls every other
// entry as a BidCos interface (init, listDevices, getParamsetDescription, getLinks), which an
// addon's interface does not answer (B-228) and BidCos-Wired has no use for. occulited's own list
// is the file's entries plus BidCos-Wired while hs485d runs plus the addons' interfaces
// (addoniface), and everything in occulited that enumerates interfaces reads it: lite-rpc and the
// subscriber, the radio pages, the metadata's interface checks.

// Interfaces is occulited's own interface list: InterfacesList.xml's entries (an old addon or
// BidCos-Wired entry left in it is skipped), BidCos-Wired while hs485d is switched on (its
// marker, the radio run's and the Interfaces page's rule), and the addons' interfaces as the last
// sync listed them. A name the file has already is never added twice. Empty without the file: the
// radio run writes it at boot, and nothing runs before.
func (r Root) Interfaces() []Interface {
	text := readFile(r.join(InterfacesListPath))
	out := []Interface{}
	if text == "" {
		return out
	}
	has := map[string]bool{}
	for _, i := range parseInterfacesList(text) {
		if i.Name == radio.BidCosWired.Name || addoniface.Is(i.Name) {
			continue
		}
		has[strings.ToLower(i.Name)] = true
		out = append(out, i)
	}
	add := func(name, url, info string) {
		if has[strings.ToLower(name)] {
			return
		}
		has[strings.ToLower(name)] = true
		out = append(out, Interface{Name: name, URL: url, Info: info, Subscribers: []InterfaceSubscriber{}})
	}
	if r.WiredRuns() {
		add(radio.BidCosWired.Name, radio.BidCosWired.URL, radio.BidCosWired.Info)
	}
	for _, e := range addoniface.List() {
		add(e.Name, e.URL, e.Name)
	}
	return out
}

// WiredRuns says whether hs485d is switched on: its marker, which the radio run writes at boot from
// hs485d.conf and the Interfaces page's write of the wired gateways keeps (B-163).
func (r Root) WiredRuns() bool {
	_, err := os.Stat(r.join(HS485DEnabledMarker))
	return err == nil
}

// CleanInterfacesList takes what D-128 keeps out of InterfacesList.xml out of it: a BidCos-Wired
// entry (hs485d's loader wrote one at every start before it ran with -dw, the radio run and the
// Interfaces page did too) and the addons' interfaces (task 169 listed them there). The other
// entries stay byte for byte. Answers the names taken out; at every start and every addon sync,
// so an update from a system that had them leaves none.
func (r Root) CleanInterfacesList() []string {
	path := r.join(InterfacesListPath)
	text := readFile(path)
	if text == "" {
		return nil
	}
	owned := map[string]bool{}
	for _, e := range addoniface.Parse([]byte(readFile(r.join(addoniface.File)))) {
		owned[strings.ToLower(e.Name)] = true
	}
	for _, e := range addoniface.List() {
		owned[strings.ToLower(e.Name)] = true
	}
	var keep []radio.Interface
	var gone []string
	for _, i := range radio.ParseInterfaces(text) {
		if i.Name == radio.BidCosWired.Name || owned[strings.ToLower(i.Name)] {
			gone = append(gone, i.Name)
			continue
		}
		keep = append(keep, i)
	}
	if len(gone) == 0 {
		return nil
	}
	if err := writeFileAtomic(path, []byte(radio.RenderInterfaces(text, keep)), 0o644); err != nil {
		return nil
	}
	return gone
}
