package meta

import (
	"encoding/json"
	"testing"
)

// occulited task 232: an addon whose id is no valid namespace writes names, but no namespace.
func TestInterfaceBulkNamespaceName(t *testing.T) {
	s, _ := New(nil, nil)
	name := "Regen"
	if _, _, err := s.InterfaceBulk(nil, "Logic", "Lo_gic", map[string]ObjectPatch{"Logic.var-regen:1": {Name: &name}}, nil); err != nil {
		t.Fatal(err)
	}
	_, _, err := s.InterfaceBulk(nil, "Logic", "Lo_gic", map[string]ObjectPatch{"Logic.var-regen:1": {Meta: map[string]json.RawMessage{"Lo_gic": json.RawMessage(`{}`)}}}, nil)
	if errCode(err) != ErrInvalidBody {
		t.Fatalf("%v", err)
	}
}
