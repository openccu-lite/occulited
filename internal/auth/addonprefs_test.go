package auth

import (
	"errors"
	"path/filepath"
	"testing"
)

// occulited task 234: kept with the account in users.json - read again after a reopen, gone with
// the account, dropped from every account at the addon's uninstall.
func TestAddonPreferencesStore(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, Options{SessionDir: filepath.Join(dir, "s")})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Setup("admin", "secret123"); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateUser("bob", "secret123", RoleUser, false); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"admin", "bob"} {
		if _, err := s.SetAddonPreferences(u, "devices", []byte(`{"expert":true}`)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SetAddonPreferences("nobody", "devices", []byte(`{"a":1}`)); !errors.Is(err, ErrUnknownUser) {
		t.Fatalf("unknown user: %v", err)
	}
	if got, ok := s.AddonPreferences("nobody", "devices"); ok || string(got) != "{}" {
		t.Fatalf("unknown user read: %s %v", got, ok)
	}
	if _, err := s.SetAddonPreferences("bob", "x/y", []byte(`{}`)); !errors.Is(err, ErrBadAddonPreferences) {
		t.Fatalf("bad id: %v", err)
	}
	// clearing what is not there writes nothing and answers {}
	if got, err := s.SetAddonPreferences("bob", "logic", []byte(`{}`)); err != nil || string(got) != "{}" {
		t.Fatalf("clear absent: %s %v", got, err)
	}
	s2, err := Open(dir, Options{SessionDir: filepath.Join(dir, "s")})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := s2.AddonPreferences("bob", "devices"); string(got) != `{"expert":true}` {
		t.Fatalf("after reopen: %s", got)
	}
	s.ForgetAddon("devices")
	s.ForgetAddon("devices") // nothing left: no write
	for _, u := range []string{"admin", "bob"} {
		if got, _ := s.AddonPreferences(u, "devices"); string(got) != "{}" {
			t.Fatalf("%s after forget: %s", u, got)
		}
	}
	// the cap on addons per account
	for i := 0; i < maxPreferenceAddons; i++ {
		if _, err := s.SetAddonPreferences("bob", "a"+string(rune('a'+i%26))+string(rune('a'+i/26)), []byte(`{"x":1}`)); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, err := s.SetAddonPreferences("bob", "onemore", []byte(`{"x":1}`)); !errors.Is(err, ErrBadAddonPreferences) {
		t.Fatalf("over the cap: %v", err)
	}
	if err := s.DeleteUser("bob"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.AddonPreferences("bob", "aaa"); ok {
		t.Fatal("bob is still there")
	}
}
