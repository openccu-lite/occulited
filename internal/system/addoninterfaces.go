package system

import (
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"

	"github.com/hobbyquaker/occulited/internal/addoniface"
	"github.com/hobbyquaker/occulited/internal/radio"
)

// occulited task 169: an addon may provide an interface (runtime.rpc_interface) - lite-addon-logic's
// variables and programs as devices. The system lists it in its own interface list (Root.Interfaces;
// never InterfacesList.xml, D-128) while the addon is installed and switched on (its rc.d entry
// executable, its unit not switched off on the Services page). One sync decides it, from the stored
// manifests, after an install, an update, an uninstall, a switch either way and at every start - as
// runtime.bin's profile snippets (addonprofile.go). The list goes to addoniface and its record
// addoniface.File; the subscriber reads the list within its watch interval and registers or drops
// the interface.

// addonInterfacesWanted are the interfaces of the installed, switched-on addons whose stored
// manifest declares one, sorted by addon id; a name two addons declare goes to the first.
func (r Root) addonInterfacesWanted(off func(id string) bool) []addoniface.Entry {
	entries, err := os.ReadDir(r.join(AddonPolicyDir))
	if err != nil {
		return nil
	}
	var ids []string
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), AddonManifestSuffix); ok && addonIDRe.MatchString(id) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var out []addoniface.Entry
	taken := map[string]string{}
	for _, id := range ids {
		m := r.ReadAddonManifest(id)
		if m == nil || m.Runtime == nil || m.Runtime.RPCInterface == nil || m.Runtime.RPCInterface.Validate() != nil {
			continue
		}
		if !r.AddonEnabled(id) || (off != nil && off(id)) {
			continue
		}
		ri := m.Runtime.RPCInterface
		if other, ok := taken[strings.ToLower(ri.Name)]; ok {
			slog.Warn("addons: rpc_interface: the name is another addon's", "addon", id, "interface", ri.Name, "other", other)
			continue
		}
		taken[strings.ToLower(ri.Name)] = id
		out = append(out, addoniface.Entry{Name: ri.Name, Addon: id, URL: ri.URL()})
	}
	return out
}

// InterfacesListPath is the CCU's interface list (/usr/local/etc/config).
const InterfacesListPath = "/etc/config/InterfacesList.xml"

// SyncAddonInterfaces brings occulited's list of the addons' interfaces (addoniface and its record
// File) in line with the addons, and keeps them out of InterfacesList.xml (D-128: they are
// occulited's own list's, never the file's - CleanInterfacesList). Answers the names added and
// removed ("+Logic", "-Logic"). A name of the system's own list - a radio's, an entry the user
// added to the file, BidCos-Wired - is never taken: the addon's interface is left out and logged.
func (r Root) SyncAddonInterfaces(off func(id string) bool) []string {
	want := r.addonInterfacesWanted(off)
	// what the system listed before: the record, and this process's list
	before := map[string]string{}
	for _, e := range addoniface.Parse([]byte(readFile(r.join(addoniface.File)))) {
		before[e.Name] = e.URL
	}
	for _, e := range addoniface.List() {
		before[e.Name] = e.URL
	}
	r.CleanInterfacesList()
	taken := map[string]bool{strings.ToLower(radio.BidCosWired.Name): true}
	for _, i := range radio.ParseInterfaces(readFile(r.join(InterfacesListPath))) {
		taken[strings.ToLower(i.Name)] = true
	}
	var listed []addoniface.Entry
	for _, e := range want {
		if taken[strings.ToLower(e.Name)] {
			slog.Warn("addons: rpc_interface: the system has an interface of that name already; the addon's is left out", "addon", e.Addon, "interface", e.Name)
			continue
		}
		listed = append(listed, e)
	}
	var changes []string
	now := map[string]bool{}
	for _, e := range listed {
		now[e.Name] = true
		if url, ok := before[e.Name]; !ok || url != e.URL {
			changes = append(changes, "+"+e.Name)
		}
	}
	var gone []string
	for name, url := range before {
		if !now[name] {
			gone = append(gone, "-"+name)
		} else {
			for _, e := range listed {
				if e.Name == name && e.URL != url {
					gone = append(gone, "-"+name) // moved to another port: dropped and listed anew
				}
			}
		}
	}
	sort.Strings(gone)
	changes = append(gone, changes...)
	addoniface.Set(listed)
	rec := r.join(addoniface.File)
	enc := addoniface.Encode(listed)
	if readFile(rec) != string(enc) {
		if len(listed) == 0 {
			if _, err := os.Stat(rec); err == nil {
				_ = Priv.Remove(rec)
			}
		} else if err := writeFileAtomic(rec, enc, 0o644); err != nil {
			slog.Warn("addons: rpc_interface: the record could not be written", "file", addoniface.File, "err", err)
		}
	}
	for _, c := range changes {
		msg := "addons: rpc_interface listed"
		if c[0] == '-' {
			msg = "addons: rpc_interface removed"
		}
		slog.Info(msg, "interface", c[1:])
	}
	return changes
}

// LoadAddonInterfaces sets addoniface's list from the record at start, before the first sync: the
// radio views leave the interfaces out from the first poll on.
func (r Root) LoadAddonInterfaces() {
	addoniface.Set(addoniface.Parse([]byte(readFile(r.join(addoniface.File)))))
}

// forgetInterfaceNames removes the metadata's objects of the interface an uninstalled addon
// provided (occulited B-160): the addon named its devices there (POST
// /interfaces/{interface}/objects:bulk), and with the addon gone nothing lists, renames or removes
// them. Only after an uninstall that removed the addon (its rc.d entry is gone - a failed
// uninstall keeps the addon and its names), never at a switch-off, and never when the name is
// still in the system's interface list (another addon's, a radio's or one the user added) or
// declared by another installed addon. Answers
// its line for the uninstall's list of what the system removed, "" for nothing.
func (a *SystemdAddons) forgetInterfaceNames(id, iface string) string {
	if iface == "" || a.InterfaceGone == nil {
		return ""
	}
	root := a.Scripts.Root
	if _, err := os.Lstat(root.join("/usr/local/etc/config/rc.d/" + id)); err == nil {
		return ""
	}
	if addoniface.Is(iface) {
		return ""
	}
	for _, i := range root.Interfaces() {
		if strings.EqualFold(i.Name, iface) {
			return ""
		}
	}
	// an installed addon that is switched off keeps the name too: its manifest is still stored
	if entries, err := os.ReadDir(root.join(AddonPolicyDir)); err == nil {
		for _, e := range entries {
			other, ok := strings.CutSuffix(e.Name(), AddonManifestSuffix)
			if !ok || other == id {
				continue
			}
			if m := root.ReadAddonManifest(other); m != nil && m.Runtime != nil && m.Runtime.RPCInterface != nil && strings.EqualFold(m.Runtime.RPCInterface.Name, iface) {
				return ""
			}
		}
	}
	n, err := a.InterfaceGone(iface)
	if err != nil {
		slog.Warn("addons: rpc_interface: the interface's names could not be removed from the metadata", "addon", id, "interface", iface, "err", err)
		return ""
	}
	if n == 0 {
		return ""
	}
	slog.Info("addons: rpc_interface: the interface's names removed from the metadata", "addon", id, "interface", iface, "objects", n)
	return fmt.Sprintf("metadata: %d names of %s", n, iface)
}
