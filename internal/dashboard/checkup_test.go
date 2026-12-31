package dashboard

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCheckup(t *testing.T) {
	origin, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(origin.Addr().String())

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply, ok := map[string]string{
			"/cdn/v1/domains/example.com":           `{"data":{"type":"partial","status":"active","restriction":[],"plan":{"name":"pro"}}}`,
			"/cdn/v1/dns/example.com/records":       fmt.Sprintf(`{"data":[{"type":"a","name":"@","cloud":true,"value":[{"ip":"127.0.0.1","port":%s}]}]}`, port),
			"/cdn/v1/ssl/example.com":               `{"data":{"ssl_status":true,"tls_version":"TLSv1.3"}}`,
			"/cdn/v1/waf/example.com/settings":      `{"data":{"is_enabled":false,"mode":"off"}}`,
			"/cdn/v1/firewall/example.com/settings": `{"data":{"is_enabled":true,"default_action":"al\u001b[2Jlow"}}`,
			"/cdn/v1/smart-checker/example.com/latest": `{"data":{"created_at":"2020-01-01T00:00:00Z",
				"details":[{"id":"cloud_icon","status":"troubled"}]}}`,
		}[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = io.WriteString(w, reply)
	}))
	defer api.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", api.URL)

	code := http.StatusBadGateway
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			http.Redirect(w, r, "https://example.com/", http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(code)
	})
	secure, plain := httptest.NewTLSServer(site), httptest.NewServer(site)
	defer secure.Close()
	defer plain.Close()

	run := func() *checkup {
		t.Helper()
		c := newCheckup("Example.com", newClient(func(*http.Request) error { return nil }))
		transport := secure.Client().Transport.(*http.Transport).Clone()
		transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			to := plain
			if strings.HasSuffix(address, ":443") {
				to = secure
			}
			return new(net.Dialer).DialContext(ctx, network, to.Listener.Addr().String())
		}
		c.web.Transport = transport
		if err := c.run(t.Context()); err != nil {
			t.Fatal(err)
		}
		return c
	}
	expect := func(c *checkup, want map[string]string) {
		t.Helper()
		for id, status := range want {
			if k := c.find(id); k.Status != status {
				t.Errorf("%s is %q, want %q: %s", id, k.Status, status, k.Detail)
			}
		}
	}

	c := run()
	expect(c, map[string]string{"status": passed, "nameservers": skipped, "website": failed, "certificate": passed, "redirect": passed,
		"origin": passed, "tls": passed, "firewall": passed, "waf": caution, "caching": caution, "smart-checker": skipped})
	if k := c.find("website"); k.Cause != "" || k.Fix == "" {
		t.Errorf("a reachable origin was blamed: %+v", k)
	}

	// The same error with a dead origin is one problem, fixed at the origin.
	_ = origin.Close()
	c = run()
	expect(c, map[string]string{"website": failed, "origin": failed})
	if k := c.find("website"); k.Cause != "origin" || k.Fix != "" {
		t.Errorf("website was not blamed on the origin: %+v", k)
	}
	screen := c.table(c.rows(true), 80, 0) + "\n" + c.report(time.Second, 80)
	if strings.Contains(screen, "\x1b[2J") {
		t.Error("escape code from the API reached the screen")
	}
	if w := lipgloss.Width(c.table(c.rows(true), 80, 0)); w > 80 {
		t.Errorf("table is %d wide, want at most 80", w)
	}
	for _, want := range []string{"1 problem ·", "1. Origin: Connection", `vergecloud cdn waf settings update example.com --data '{"mode":"detect"}'`} {
		if !strings.Contains(ansi.Strip(screen), want) {
			t.Errorf("missing %q in\n%s", want, ansi.Strip(screen))
		}
	}

	// An origin that only accepts the edge is no problem on a site that works.
	code = http.StatusOK
	expect(run(), map[string]string{"website": passed, "origin": skipped})
}
