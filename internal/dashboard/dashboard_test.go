package dashboard

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestDashboard(t *testing.T) {
	replies := map[string]string{
		"/cdn/v1/domains": `{"data":[{"domain":"a.example","status":"active","plan":{"name":"pro"}},{"domain":"evil\u001b[2J.example","status":"moved"}]}`,
		"/cdn/v1/reports/a.example/status": `{"data":{"statistics":{"status_codes":{"2xx_sum":90,"3xx_sum":0,"4xx_sum":10,"5xx_sum":0}},
			"charts":{"status_code":[{"date":"2026-01-01T00:00:00Z","2xx":90,"4xx":10}]}}}`,
		"/cdn/v1/dns/a.example/records": `{"data":[{"type":"a","name":"www","value":[{"ip":"192.0.2.1","port":null},{"ip":"192.0.2.2"}],"ttl":120,"cloud":true},
			{"type":"mx","name":"@","value":{"host":"mail.example","priority":10},"ttl":120,"cloud":false}]}`,
		"/cdn/v1/ssl/a.example": `{"data":{"ssl_status":true,"certificates":[{"active":true,"domain_names":["a.example"],"expiry_date":"2020-01-01T00:00:00Z"}]}}`,
	}
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			body, _ := io.ReadAll(r.Body)
			sent = r.Method + " " + string(body)
		}
		reply, ok := replies[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			reply = `{"message":"Route not found"}`
		}
		_, _ = io.WriteString(w, reply)
	}))
	defer server.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", server.URL)

	m := newModel(t.Context(), func(*http.Request) error { return nil })
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 32})
	run := func(cmd tea.Cmd) {
		if cmd != nil {
			m.Update(cmd())
		}
	}
	expect := func(page string, want ...string) {
		t.Helper()
		screen := m.screen()
		if strings.Contains(screen, "\x1b[2J") {
			t.Errorf("%s: escape code from the API reached the screen", page)
		}
		if w, h := lipgloss.Width(screen), lipgloss.Height(screen); w > m.width || h > m.height {
			t.Errorf("%s: %d x %d does not fit %d x %d", page, w, h, m.width, m.height)
		}
		for _, s := range want {
			if !strings.Contains(ansi.Strip(screen), s) {
				t.Errorf("%s: missing %q in\n%s", page, s, ansi.Strip(screen))
			}
		}
	}

	run(m.load(false))
	expect("domains", "a.example", "● active", "○ moved", "1 of 2")
	run(m.press("enter"))
	expect("overview", "Requests", "100", "90.0%", "unavailable") // The other reports are 404.
	late := m.press("2")
	m.press("1")
	run(late) // A response for a page that is no longer open.
	expect("overview after late response", "Status codes")
	m.press("2")
	expect("dns", "192.0.2.1, 192.0.2.2", "10 mail.example", "● proxied", "○ dns only")
	m.filter = "mx"
	if _, rows := m.rows(); len(rows) != 1 {
		t.Errorf("filter kept %d rows, want 1", len(rows))
	}
	run(m.press("3"))
	expect("ssl", "● on", "○ expired 2020-01-01")
	delete(replies, "/cdn/v1/ssl/a.example")
	run(m.press("r"))
	if m.press("/"); m.filtering {
		t.Error("filter opened on a failed page")
	}
	run(m.press("4"))
	expect("security", "Could not load this page", "Route not found (status 404)")

	// A fix is only sent after a yes, and then the checks run again.
	c := newCheckup("a.example", m.api)
	c.set("waf", caution, "off", "Start in detect mode.", "waf settings update a.example")
	c.offer("waf", http.MethodPatch, "/waf/a.example/settings", `{"mode":"detect"}`)
	m.press("6")
	m.Update(loaded{m.key(), result{data: c}})
	if m.press("f"); m.confirm != nil {
		t.Error("offered a fix for a check without one")
	}
	for m.check().ID != "waf" {
		m.press("down")
	}
	expect("checkup", "! warning", "Start in detect mode.", "f Fix")
	m.press("f")
	expect("confirm", "Run this on a.example now?")
	if cmd := m.press("n"); cmd != nil || m.confirm != nil {
		t.Error("n did not cancel the fix")
	}
	m.press("f")
	run(m.press("y"))
	expect("refused fix", "Not applied: Route not found (status 404)")
	replies["/cdn/v1/waf/a.example/settings"] = `{"data":{}}`
	m.press("f")
	run(m.press("y"))
	if want := `PATCH {"mode":"detect"}`; sent != want {
		t.Errorf("sent %q, want %q", sent, want)
	}
	if !m.pending[m.key()] || m.results[m.key()].data == any(c) {
		t.Error("the checks did not run again after the fix")
	}
	m.Update(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	expect("smallest window", "6 Checkup")

	// A long result leaves room for the button.
	c = newCheckup("a.example", m.api)
	c.set("status", caution, strings.Repeat("long result ", 80), "Fix it.", "domains list")
	c.offer("status", http.MethodGet, "/", "")
	m.Update(loaded{m.key(), result{data: c}})
	m.press("home")
	expect("long result", "long result", "f Fix")
	c.find("status").problem = strings.Repeat("long reason ", 80)
	expect("long reason", "Not applied: long reason", "f Try again")

	// A page requested before a fix is requested again after it.
	m.press("5")
	m.Update(fixed{"a.example", "a.example/Checkup", "waf", true})
	if _, cmd := m.Update(loaded{m.key(), result{data: caching{}}}); cmd == nil || m.results[m.key()].data != nil {
		t.Error("kept settings from before the fix")
	}

	m.press("esc")
	expect("back", "Edge network console")
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	expect("small window", "Make the window")
}

func TestAllPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := pageSize
		if r.FormValue("page") == "2" {
			n = 1
		}
		_, _ = io.WriteString(w, `{"data":[`+strings.Repeat(`{"domain":"a.example"},`, n-1)+`{"domain":"last`+r.FormValue("page")+`.example"}]}`)
	}))
	defer server.Close()
	t.Setenv("VERGECLOUD_ENDPOINT", server.URL)

	list, err := all[domain](t.Context(), newClient(func(*http.Request) error { return nil }), "/domains")
	if err != nil || len(list) != pageSize+1 || list[pageSize].Name != "last2.example" {
		t.Errorf("got %d domains, error %v", len(list), err)
	}
}
