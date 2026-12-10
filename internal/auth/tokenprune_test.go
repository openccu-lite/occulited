package auth

import (
	"path/filepath"
	"testing"
	"time"
)

// task 215: a token that expired more than 30 days ago is deleted - at the start (PruneTokens) and
// once a day by Sweep; until then it stays listed as expired; a token without an end stays
func TestPruneExpiredTokens(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	clock := now
	s, err := Open(t.TempDir(), Options{Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	soon, later := now.Add(time.Hour), now.Add(10*24*time.Hour)
	for name, exp := range map[string]*time.Time{"old": &soon, "recent": &later, "forever": nil} {
		if _, err := s.CreateToken(name, TokenOptions{Scopes: Scopes{ScopeMetaRead}, Expires: exp}); err != nil {
			t.Fatal(err)
		}
	}
	names := func() (out []string) {
		for _, x := range s.Tokens() {
			out = append(out, x.Name)
		}
		return out
	}
	// 20 days after: "old" is expired, still listed
	clock = now.Add(20 * 24 * time.Hour)
	if n := s.PruneTokens(); n != 0 || len(names()) != 3 {
		t.Fatalf("20 days: %d %v", n, names())
	}
	// 31 days after old's end: it goes; Sweep the same day does not look again
	clock = soon.Add(TokenExpiredKeep + time.Minute)
	s.tokensPruned = clock.Add(-time.Hour)
	s.Sweep()
	if len(names()) != 3 {
		t.Fatalf("swept within a day: %v", names())
	}
	clock = clock.Add(24 * time.Hour)
	s.Sweep()
	if got := names(); len(got) != 2 || got[0] != "forever" || got[1] != "recent" {
		t.Fatalf("after the daily sweep: %v", got)
	}
	// and it is gone from the file: a store opened again does not have it
	s2, err := Open(filepath.Dir(s.path), Options{Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Tokens()) != 2 {
		t.Fatalf("reopened: %v", s2.Tokens())
	}
	// recent expires 30+ days later: PruneTokens (the start) takes it
	clock = later.Add(TokenExpiredKeep + time.Second)
	if n := s2.PruneTokens(); n != 1 || len(s2.Tokens()) != 1 || s2.Tokens()[0].Name != "forever" {
		t.Fatalf("start: %d %v", n, s2.Tokens())
	}
}
