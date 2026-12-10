package auth

// occulited task 234: an addon's own settings per account - Devices' expert mode (lite-addon-devices
// D-7), later Logic's and Alarm's UI settings now in the browser's localStorage. A small JSON object
// per account and addon, kept with the account in users.json (so it is in the backup, and gone
// with the account), dropped from every account when the addon is uninstalled (ForgetAddon).

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// MaxAddonPreferenceBytes bounds one addon's object for one account (compact JSON): settings, not
// data - users.json is read on every login.
const MaxAddonPreferenceBytes = 8192

// ErrBadAddonPreferences is a body the store will not keep; the message says why.
var ErrBadAddonPreferences = errors.New("invalid addon preferences")

// AddonPreferences answers an account's object for addon, {} when it has none, and whether the
// account exists.
func (s *Store) AddonPreferences(name, addon string) (json.RawMessage, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.reload()
	u, ok := s.users[name]
	if !ok || u.AddonPreferences[addon] == nil {
		return json.RawMessage(`{}`), ok
	}
	// users.json is written indented, and the object with it: answered compact, as it was stored
	var out bytes.Buffer
	if json.Compact(&out, u.AddonPreferences[addon]) != nil {
		return json.RawMessage(`{}`), true
	}
	return json.RawMessage(out.Bytes()), true
}

// SetAddonPreferences replaces an account's object for addon; an empty object removes it.
// ErrUnknownUser for a name that is no account, ErrBadAddonPreferences for an id or a body the
// store will not keep. Answers what is stored.
func (s *Store) SetAddonPreferences(name, addon string, body []byte) (json.RawMessage, error) {
	if !addonScopeID.MatchString(addon) {
		return nil, fmt.Errorf("%w: %q is no addon id", ErrBadAddonPreferences, addon)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		return nil, fmt.Errorf("%w: the body is a JSON object", ErrBadAddonPreferences)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, body); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadAddonPreferences, err)
	}
	if compact.Len() > MaxAddonPreferenceBytes {
		return nil, fmt.Errorf("%w: %d bytes, at most %d", ErrBadAddonPreferences, compact.Len(), MaxAddonPreferenceBytes)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.reload()
	u, ok := s.users[name]
	if !ok {
		return nil, ErrUnknownUser
	}
	if len(obj) == 0 {
		if u.AddonPreferences[addon] == nil {
			return json.RawMessage(`{}`), nil
		}
		delete(u.AddonPreferences, addon)
		if len(u.AddonPreferences) == 0 {
			u.AddonPreferences = nil
		}
		return json.RawMessage(`{}`), s.save()
	}
	if _, have := u.AddonPreferences[addon]; !have && len(u.AddonPreferences) >= maxPreferenceAddons {
		return nil, fmt.Errorf("%w: at most %d addons per account", ErrBadAddonPreferences, maxPreferenceAddons)
	}
	if u.AddonPreferences == nil {
		u.AddonPreferences = map[string]json.RawMessage{}
	}
	stored := json.RawMessage(compact.Bytes())
	u.AddonPreferences[addon] = stored
	return append(json.RawMessage(nil), stored...), s.save()
}

// ForgetAddon drops addon's preferences from every account (its uninstall).
func (s *Store) ForgetAddon(addon string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.reload()
	changed := false
	for _, u := range s.users {
		if _, ok := u.AddonPreferences[addon]; ok {
			delete(u.AddonPreferences, addon)
			if len(u.AddonPreferences) == 0 {
				u.AddonPreferences = nil
			}
			changed = true
		}
	}
	if changed {
		_ = s.save()
	}
}
