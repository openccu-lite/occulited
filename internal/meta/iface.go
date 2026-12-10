package meta

import "strings"

// occulited task 232: an addon that provides an interface (lite-addon-logic's Logic) writes the
// objects of that interface - their names (occulited task 169) and, besides them, its own metadata
// namespace, named like the addon (`meta.logic.channel` on `Logic.var-…:1`: the channel a variable
// belongs to). Nothing else: no enums (rooms and functions stay the user's), no other namespace, no
// object of another interface. The HTTP route (POST /interfaces/{interface}/objects:bulk) decides
// which interface and namespace the caller has; the store holds the rule, so both implementations
// of the corpus (D-16) run it.

// InterfaceBulk is Bulk for the addon that provides iface and owns namespace: every ref on iface,
// a patch carries a name, the namespace, or both. invalid-ref for a ref of another interface,
// invalid-body for enums, another namespace, or a namespace that is not a valid one.
func (s *Store) InterfaceBulk(ifMatch *uint64, iface, namespace string, set map[string]ObjectPatch, del []string) (uint64, bool, error) {
	if err := checkInterfaceBulk(iface, namespace, set, del); err != nil {
		return 0, false, err
	}
	return s.Bulk(ifMatch, set, del)
}

func checkInterfaceBulk(iface, namespace string, set map[string]ObjectPatch, del []string) error {
	prefix := iface + "."
	for ref, p := range set {
		if !strings.HasPrefix(ref, prefix) {
			return errf(ErrInvalidRef, "ref %s is not on the interface %s", ref, iface)
		}
		if p.Enums != nil {
			return errf(ErrInvalidBody, "the rooms and functions of %s stay the user's: only its name and the %s namespace can be set here", ref, namespace)
		}
		for ns := range p.Meta {
			if ns != namespace {
				return errf(ErrInvalidBody, "only the namespace %s can be set here, not %s", namespace, ns)
			}
			if !idRe.MatchString(ns) {
				return errf(ErrInvalidBody, "%q is no valid namespace", ns)
			}
		}
	}
	for _, ref := range del {
		if !strings.HasPrefix(ref, prefix) {
			return errf(ErrInvalidRef, "ref %s is not on the interface %s", ref, iface)
		}
	}
	return nil
}
