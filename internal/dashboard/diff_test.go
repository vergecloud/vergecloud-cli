package dashboard

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDiff(t *testing.T) {
	broken := false
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := strings.Contains(r.URL.Path, "b.example")
		reply := `{"data":{"same":1}}`
		switch {
		case broken && b:
			w.WriteHeader(http.StatusForbidden)
			return
		case strings.Contains(r.URL.Path, "/ssl/") && b:
			reply = `{"data":{"tls_version":"","certificates":[{"id":"2"}]}}`
		case strings.Contains(r.URL.Path, "/ssl/"):
			reply = `{"data":{"tls_version":"TLSv1.2","certificates":[{"id":"1"}]}}`
		case strings.Contains(r.URL.Path, "/waf/") && b:
			reply = `{"data":{"headers":["y","x"],"packages":[{"id":"p","is_enabled":false}]}}`
		case strings.Contains(r.URL.Path, "/waf/"):
			reply = `{"data":{"headers":["x","y"],"packages":[{"id":"q","is_enabled":true},{"id":"p","is_enabled":true}]}}`
		}
		_, _ = w.Write([]byte(reply))
	}))
	defer api.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", api.URL)
	c := newClient(func(*http.Request) error { return nil })

	got, err := diff(t.Context(), c, []string{"a.example", "b.example"})
	want := []difference{
		{"ssl.tls_version", [2]string{"TLSv1.2", `""`}},
		{"waf.packages.p.is_enabled", [2]string{"true", "false"}},
		{"waf.packages.q.is_enabled", [2]string{"true", ""}},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v\nwant %v", got, err, want)
	}
	if got, err := diff(t.Context(), c, []string{"a.example", "a.example"}); err != nil || len(got) != 0 {
		t.Errorf("a domain differs from itself: %v, %v", got, err)
	}
	broken = true
	if _, err := diff(t.Context(), c, []string{"a.example", "b.example"}); err == nil {
		t.Error("unreadable settings were compared")
	}
}

func TestFlattenNull(t *testing.T) {
	out := map[string]string{}
	flatten(out, "s", map[string]any{"text": "null", "unset": nil})
	if out["s.text"] != `"null"` || out["s.unset"] != "null" {
		t.Errorf("got %v", out)
	}
}

func TestDiffTable(t *testing.T) {
	list := []difference{
		{"ssl.quic_status", [2]string{"true", "false"}},
		{"waf.packages.p.disabled_rules", [2]string{`["1", "2"]`, `["2"]`}},
		{"waf.packages.q.is_enabled", [2]string{"", "true"}},
		{"waf.packages.q.params.severity", [2]string{"", "1"}},
		{"caching.cache_max_size", [2]string{"134217728", ""}},
		{"caching.cache_new_field", [2]string{`""`, "x"}},
	}
	out := ansi.Strip(diffTable(list, []string{"a.example", "b.example"}, 80))
	for _, want := range []string{"HTTP/3 (QUIC)", "● on", "○ off", "p: disabled rules", "2 entries, only here: 1", "1 entry ",
		"q package", "not installed", "128 MB", "–", "New field", "not set", "5 differences · 1 SSL/TLS · 2 WAF · Firewall equal · 2 Caching"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in\n%s", want, out)
		}
	}
	if strings.Contains(out, "severity") {
		t.Error("a package that one domain lacks has more than one row")
	}
	if w := lipgloss.Width(out); w > 80 {
		t.Errorf("the table is %d wide", w)
	}
}
