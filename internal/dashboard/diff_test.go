package dashboard

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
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
