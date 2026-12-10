package httpapi

// occulited task 234: an addon's own settings of the caller's account - GET and PUT
// /api/auth/v1/me/addon-preferences/{addon}, self like /me/preferences. The addon's page calls it
// with the user's session; its daemon with the same session id as Bearer, on that session's behalf.
// An addon that is not installed has none (404 unknown-addon); a session without an account (auth
// mode off, a token) reads {} and cannot write (409 no-account).

import (
	"errors"
	"io"
	"net/http"

	"github.com/hobbyquaker/occulited/internal/auth"
)

// installedAddon answers false (and writes the 404) for an addon id that is not installed; without
// the list (development, tests) every well-formed id passes and the store checks the shape.
func (a *AuthAPI) installedAddon(w http.ResponseWriter, id string) bool {
	if a.Addons == nil {
		return true
	}
	if _, ok := a.Addons()[id]; !ok {
		writeJSON(w, http.StatusNotFound, apiError{Error: "unknown-addon", Message: "no addon " + id + " is installed"})
		return false
	}
	return true
}

func (a *AuthAPI) addonPreferences(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("addon")
	if !a.installedAddon(w, id) {
		return
	}
	p, _ := a.Store.AddonPreferences(SessionFrom(r).User, id)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(p, '\n'))
}

func (a *AuthAPI) putAddonPreferences(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("addon")
	if !a.installedAddon(w, id) {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, auth.MaxAddonPreferenceBytes*4+1))
	if err != nil {
		badBody(w, err)
		return
	}
	if len(body) > auth.MaxAddonPreferenceBytes*4 {
		writeJSON(w, http.StatusRequestEntityTooLarge, apiError{Error: "too-large", Message: "addon preferences are a small JSON object"})
		return
	}
	stored, err := a.Store.SetAddonPreferences(SessionFrom(r).User, id, body)
	switch {
	case errors.Is(err, auth.ErrUnknownUser):
		writeJSON(w, http.StatusConflict, apiError{Error: "no-account", Message: "this session has no account to keep preferences with"})
		return
	case errors.Is(err, auth.ErrBadAddonPreferences):
		badBody(w, err)
		return
	case err != nil:
		authErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(stored, '\n'))
}
