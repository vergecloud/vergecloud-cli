package dashboard

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRestore(t *testing.T) {
	replies := map[string]string{
		"/ssl/a.example":               `{"tls_version":"TLSv1.2","https_redirect":true,"certificates":[{"id":"1"}]}`,
		"/waf/a.example/settings":      `{"is_enabled":true,"mode":"protect","packages":[{"id":"p","is_enabled":true,"params":{"severity":2}},{"id":"gone","is_enabled":true}]}`,
		"/firewall/a.example/settings": `{"is_enabled":true,"default_action":"bypass","default_action_details":{"waf":true},"verify_sni":true}`,
		"/caching/a.example":           `{"cache_status":"uri"}`,
		"/dns/a.example/records": `[
			{"id":"1","type":"a","name":"@","value":[{"ip":"192.0.2.1"}],"ttl":120,"is_protected":false},
			{"id":"2","type":"a","name":"www","value":[{"ip":"192.0.2.2"}],"ttl":120,"is_protected":false},
			{"id":"3","type":"txt","name":"@","value":{"text":"same"},"ttl":120,"is_protected":false},
			{"id":"4","type":"txt","name":"@","value":{"text":"lost"},"ttl":120,"is_protected":false},
			{"id":"5","type":"ns","name":"@","value":{"host":"old."},"ttl":120,"is_protected":true}]`,
	}
	var sent []string
	limited := true
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/cdn/v1")
		if r.Method != http.MethodGet {
			if limited {
				limited = false
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			raw, _ := io.ReadAll(r.Body)
			sent = append(sent, r.Method+" "+path+" "+string(raw))
			if path == "/caching/a.example" {
				w.WriteHeader(http.StatusUnprocessableEntity)
			}
			return
		}
		_, _ = io.WriteString(w, `{"data":`+replies[path]+`}`)
	}))
	defer api.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", api.URL)
	authorize := func(*http.Request) error { return nil }

	old, err := export(t.Context(), newClient(authorize), "a.example")
	if err != nil {
		t.Fatal(err)
	}
	if old.Settings["ssl"]["certificates"] != nil {
		t.Error("certificates were exported")
	}
	if _, notes := plan(old, backup{Domain: "a.example"}); len(notes) != 1 || !strings.Contains(notes[0], "TXT @") {
		t.Errorf("records missing in an empty backup are not listed: %v", notes)
	}
	raw, _ := json.Marshal(old)
	file := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	restore := func(args ...string) (string, error) {
		var out strings.Builder
		cmd := RestoreCommand(authorize)
		cmd.Flags().StringP("output", "o", "table", "")
		cmd.SetOut(&out)
		cmd.SetErr(io.Discard)
		cmd.SetIn(strings.NewReader("y\n"))
		cmd.SetArgs(append(args, file))
		err := cmd.ExecuteContext(t.Context())
		return ansi.Strip(out.String()), err
	}
	if out, err := restore("--yes"); err != nil || len(sent) > 0 || !strings.Contains(out, "Nothing to restore") {
		t.Errorf("an unchanged domain: %v, sent %v\n%s", err, sent, out)
	}

	replies["/ssl/a.example"] = `{"tls_version":"","https_redirect":true,"certificates":[]}`
	replies["/waf/a.example/settings"] = `{"is_enabled":true,"mode":"protect","packages":[{"id":"p","is_enabled":false,"params":{"severity":2}},{"id":"new","is_enabled":true}]}`
	replies["/firewall/a.example/settings"] = `{"is_enabled":false,"default_action":"allow","default_action_details":{},"verify_sni":true}`
	replies["/caching/a.example"] = `{"cache_status":"off"}`
	replies["/dns/a.example/records"] = `[
		{"id":"1","type":"a","name":"@","value":[{"ip":"192.0.2.9"}],"ttl":120,"is_protected":false},
		{"id":"20","type":"a","name":"www","value":[{"ip":"192.0.2.8"}],"ttl":120,"is_protected":false},
		{"id":"30","type":"txt","name":"@","value":{"text":"same"},"ttl":120,"is_protected":false},
		{"id":"5","type":"ns","name":"@","value":{"host":"new."},"ttl":120,"is_protected":true},
		{"id":"6","type":"txt","name":"extra","value":{"text":"x"},"ttl":120,"is_protected":false}]`
	out, err := restore()
	if err == nil || len(sent) > 0 {
		t.Errorf("changes without a confirmation: %v, sent %v", err, sent)
	}
	for _, want := range []string{"192.0.2.9", "192.0.2.1", "gone package", "not installed", "Minimum TLS",
		"stays as it is: WAF package new, TXT extra", "not restored: NS @"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in\n%s", want, out)
		}
	}
	if out, err = restore("--yes"); err == nil || !strings.Contains(err.Error(), "7 of 8") || !strings.Contains(out, "✗ Caching settings") {
		t.Errorf("a failed change: %v\n%s", err, out)
	}
	want := []string{
		`PATCH /ssl/a.example {"tls_version":"TLSv1.2"}`,
		`POST /waf/a.example/packages {"id":"gone","is_enabled":true}`,
		`PATCH /waf/a.example/packages/p {"is_enabled":true,"params":{"severity":2}}`,
		`PATCH /firewall/a.example/settings {"default_action":"bypass","default_action_details":{"waf":true}}`,
		`PATCH /caching/a.example {"cache_status":"uri"}`,
		`PUT /dns/a.example/records/1 {"name":"@","ttl":120,"type":"a","value":[{"ip":"192.0.2.1"}]}`,
		`PUT /dns/a.example/records/20 {"name":"www","ttl":120,"type":"a","value":[{"ip":"192.0.2.2"}]}`,
		`POST /dns/a.example/records {"name":"@","ttl":120,"type":"txt","value":{"text":"lost"}}`,
	}
	if !slices.Equal(sent, want) {
		t.Errorf("sent\n%s\nwant\n%s", strings.Join(sent, "\n"), strings.Join(want, "\n"))
	}
}

func TestCheckupAll(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cdn/v1/domains" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"domain":"p.example","status":"pending"},{"domain":"a.example","status":"active"}]}`)
	}))
	defer api.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", api.URL)
	list, err := checkAll(t.Context(), newClient(func(*http.Request) error { return nil }), func(int, int) {})
	if err != nil || len(list) != 2 || list[0].Status != failed || list[0].Error == "" || list[1].Status != skipped {
		t.Errorf("got %+v, %v", list, err)
	}

	h := newHealth(domain{}, []check{
		{Name: "TLS", Status: caution},
		{Name: "Website", Status: failed, Detail: "HTTP 502", Cause: "origin"},
		{Name: "Connection", Status: failed, Detail: "timed out"},
	}, nil)
	if h.Status != failed || h.failures != 1 || h.result() != "Connection: timed out" {
		t.Errorf("got %+v, %q", h, h.result())
	}
}
