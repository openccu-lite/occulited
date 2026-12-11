package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hobbyquaker/occulited/internal/addoniface"
	"github.com/hobbyquaker/occulited/internal/literpc"
	"github.com/hobbyquaker/occulited/internal/rpcsub"
	"github.com/hobbyquaker/occulited/internal/system"
)

// D-128 (occulited task 244): BidCos-Wired and the addons' interfaces left InterfacesList.xml for
// the system's own list. GET /api/rpc/v1/interfaces answers exactly as before the move: the same
// entries - BidCos-Wired and the addon's included - with the same name, protocol, url_path, running
// and addon. Before: the subscriber read the file that held all of them. After: the file holds the
// radios, hs485d's marker stands for BidCos-Wired and addoniface for Logic.
func TestRPCInterfacesSameAfterTheMove(t *testing.T) {
	t.Cleanup(func() { addoniface.Set(nil) })
	addoniface.Set([]addoniface.Entry{{Name: "Logic", Addon: "logic", URL: "xmlrpc://127.0.0.1:31310"}})
	ipc := func(name, url string) string {
		return "\t<ipc>\n\t\t<name>" + name + "</name>\n\t\t<url>" + url + "</url>\n\t\t<info>" + name + "</info>\n\t</ipc>\n"
	}
	radios := ipc("BidCos-RF", "xmlrpc_bin://127.0.0.1:32001") + ipc("VirtualDevices", "xmlrpc://127.0.0.1:39292/groups") + ipc("HmIP-RF", "xmlrpc://127.0.0.1:32010")
	before := "<interfaces>\n" + radios + ipc("BidCos-Wired", "xmlrpc_bin://127.0.0.1:32000") + ipc("Logic", "xmlrpc://127.0.0.1:31310") + "</interfaces>\n"
	after := "<interfaces>\n" + radios + "</interfaces>\n"

	answer := func(entries []rpcsub.Entry) string {
		t.Helper()
		sub := rpcsub.New(rpcsub.Config{Listen: "127.0.0.1:0"})
		sub.Set(entries)
		api := &SystemAPI{Root: fakeRoot(t), LiteRPC: literpc.New(literpc.Config{Sub: sub})}
		mux := http.NewServeMux()
		api.Register(mux)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, tokenRead)))
		}))
		defer srv.Close()
		st, _, raw := do(t, srv, "GET", "/api/rpc/v1/interfaces", "", nil)
		if st != 200 {
			t.Fatalf("%d %s", st, raw)
		}
		return strings.TrimSpace(raw)
	}

	// before: the file as task 169 and hs485d's loader left it, read by the subscriber
	old, err := rpcsub.ParseInterfaces([]byte(before))
	if err != nil {
		t.Fatal(err)
	}
	was := answer(old)

	// after: the system's own list, as main wires it into the subscriber
	dir := t.TempDir()
	root := system.Root(dir)
	for p, c := range map[string]string{"etc/config/InterfacesList.xml": after, "run/occulite/radio/hs485d.enabled": ""} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var own []rpcsub.Entry
	for _, i := range root.Interfaces() {
		own = append(own, rpcsub.Entry{Name: i.Name, URL: i.URL, Info: i.Info})
	}
	is := answer(own)

	const want = `[{"name":"BidCos-RF","protocol":"xmlrpc","url_path":"/api/rpc/v1/xmlrpc/BidCos-RF","running":false},` +
		`{"name":"BidCos-Wired","protocol":"xmlrpc","url_path":"/api/rpc/v1/xmlrpc/BidCos-Wired","running":false},` +
		`{"name":"HmIP-RF","protocol":"xmlrpc","url_path":"/api/rpc/v1/xmlrpc/HmIP-RF","running":false},` +
		`{"name":"Logic","protocol":"xmlrpc","url_path":"/api/rpc/v1/xmlrpc/Logic","running":false,"addon":"logic"},` +
		`{"name":"VirtualDevices","protocol":"xmlrpc","url_path":"/api/rpc/v1/xmlrpc/VirtualDevices","running":false}]`
	if was != want {
		t.Fatalf("before the move:\n%s\nwant\n%s", was, want)
	}
	if is != was {
		t.Fatalf("after the move:\n%s\nbefore\n%s", is, was)
	}
}
