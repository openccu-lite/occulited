package warnings

import (
	"strings"
	"testing"
)

// task 166: every title is in both languages, its placeholders filled from the params; an empty
// one takes its separator with it; an addon's notice brings its own words
func TestTitles(t *testing.T) {
	for id, tt := range titles {
		if tt[0] == "" || tt[1] == "" || tt[0] == tt[1] {
			t.Errorf("%s: %q", id, tt)
		}
		if strings.Count(tt[0], "{") != strings.Count(tt[1], "{") {
			t.Errorf("%s: placeholders differ: %q", id, tt)
		}
	}
	type addon struct {
		ID   string `json:"id"`
		Name string `json:"name,omitempty"`
	}
	cases := []struct {
		w      Warning
		de, en string
	}{
		{Warning{ID: "addon-failed", Variant: "a,b", Params: map[string]any{"addons": []addon{{ID: "a", Name: "Alpha"}, {ID: "b"}}}}, "Addon fehlgeschlagen: Alpha, b", "Addon failed: Alpha, b"},
		{Warning{ID: "addon-failed", Variant: "a,b"}, "Addon fehlgeschlagen: a,b", "Addon failed: a,b"},
		{Warning{ID: "backup-age", Variant: "x", Params: map[string]any{"days": 12}}, "Seit 12 Tagen keine Sicherung", "No backup for 12 days"},
		{Warning{ID: "certificate", Variant: "expired", Params: map[string]any{"days": -2}}, "Das Zertifikat des Systems ist abgelaufen", "The system's certificate has expired"},
		{Warning{ID: "certificate", Variant: "soon", Params: map[string]any{"days": 9}}, "Das Zertifikat des Systems läuft in 9 Tagen ab", "The system's certificate expires in 9 days"},
		{Warning{ID: "radio-firmware", Params: map[string]any{"device": "RPI-RF-MOD"}}, "Neuere Firmware für das Funkmodul RPI-RF-MOD liegt bereit", "Newer firmware for the radio module RPI-RF-MOD is on the system"},
		{Warning{ID: "radio-load", Params: map[string]any{"interface": "HmIP-RF"}}, "Die Funklast ist hoch: HmIP-RF", "The radio load is high: HmIP-RF"},
		{Warning{ID: AddonNoticeID, Variant: "logic/x", Params: map[string]any{"addon": "logic", "addon_name": "Logic", "title": map[string]string{"de": "Programm hängt", "en": "Program stuck"}}}, "Logic: Programm hängt", "Logic: Program stuck"},
		{Warning{ID: AddonNoticeID, Variant: "n1", Params: map[string]any{"addon": "notify"}}, "notify: n1", "notify: n1"},
		{Warning{ID: "later", Variant: "v"}, "later (v)", "later (v)"},
		{Warning{ID: "later", Variant: "plain"}, "later", "later"},
	}
	for _, c := range cases {
		got := Title(c.w)
		if got["de"] != c.de || got["en"] != c.en {
			t.Errorf("%s/%s: %v, want %q / %q", c.w.ID, c.w.Variant, got, c.de, c.en)
		}
	}
	if !HasTitle("unclean") || !HasTitle(AddonNoticeID) || HasTitle("later") {
		t.Error("HasTitle")
	}
}
