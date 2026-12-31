// Package dashboard is the full-screen view opened by `vergecloud` alone. It only
// changes settings through the fixes of the Checkup tab, after a confirmation.
package dashboard

import (
	"context"
	"net/http"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	tabOverview = iota
	tabDNS
	tabTLS
	tabSecurity
	tabCaching
	tabCheckup
)

var (
	tabs    = []string{"Overview", "DNS", "SSL/TLS", "Security", "Caching", "Checkup"}
	periods = []string{"24h", "7d", "30d"}
)

type result struct {
	data any
	err  error
	at   time.Time
}

type (
	tick   struct{}
	loaded struct {
		key string
		result
	}
	fixed struct {
		domain, key string
		check       string
		ok          bool
	}
)

type model struct {
	ctx           context.Context //nolint:containedctx // Cancels requests when the program ends.
	api           *client
	width, height int
	frame         int

	// Results are stored by page, so a late response never lands on another page.
	results map[string]result
	pending map[string]bool
	stale   map[string]bool // Pending pages requested before a fix.

	domain      *domain // nil on the domain list
	tab, period int
	cursor      int
	home        int // cursor of the domain list, restored by "back"
	filter      string
	filtering   bool

	confirm *check          // The fix waiting for a yes.
	applied map[string]bool // Fixes sent, by page and check.
}

// Run shows the dashboard until the user quits.
func Run(ctx context.Context, authorize func(*http.Request) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_, err := tea.NewProgram(newModel(ctx, authorize), tea.WithContext(ctx)).Run()
	return err
}

func newModel(ctx context.Context, authorize func(*http.Request) error) *model {
	return &model{
		ctx: ctx, api: newClient(authorize), period: 1,
		results: map[string]result{}, pending: map[string]bool{}, stale: map[string]bool{}, applied: map[string]bool{},
	}
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.load(false), nextTick()) }

func nextTick() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg { return tick{} })
}

// key names the current page in results.
func (m *model) key() string {
	switch {
	case m.domain == nil:
		return ""
	case m.tab == tabOverview:
		return string(m.domain.Name) + "/" + tabs[m.tab] + "/" + periods[m.period]
	}
	return string(m.domain.Name) + "/" + tabs[m.tab]
}

// load fetches the current page unless it is already there.
func (m *model) load(force bool) tea.Cmd {
	key := m.key()
	if _, ok := m.results[key]; m.pending[key] || ok && !force {
		return nil
	}
	m.pending[key] = true
	d, tab, period := m.domain, m.tab, periods[m.period]
	if d != nil && tab == tabCheckup {
		c := newCheckup(string(d.Name), m.api)
		m.results[key] = result{data: c} // Shows each check as it finishes.
		return func() tea.Msg {
			err := c.run(m.ctx)
			return loaded{key, result{c, err, time.Now()}}
		}
	}
	return func() tea.Msg {
		var r result
		if d == nil {
			r.data, r.err = m.api.domains(m.ctx)
		} else {
			r.data, r.err = m.api.load(m.ctx, *d, tab, period)
		}
		r.at = time.Now()
		return loaded{key, r}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tick:
		m.frame++
		return m, nextTick()
	case loaded:
		delete(m.pending, msg.key)
		if m.stale[msg.key] {
			delete(m.stale, msg.key)
			return m, m.load(false)
		}
		m.results[msg.key] = msg.result
		m.move(0)
	case fixed:
		delete(m.pending, msg.key)
		if msg.ok {
			m.applied[msg.key+msg.check] = true
			for key := range m.results { // The other tabs may show the old setting.
				if strings.HasPrefix(key, msg.domain+"/") {
					delete(m.results, key)
				}
			}
			for key := range m.pending {
				if strings.HasPrefix(key, msg.domain+"/") {
					m.stale[key] = true
				}
			}
			return m, m.load(false)
		}
	case tea.KeyPressMsg:
		if m.filtering {
			m.edit(msg)
			return m, nil
		}
		return m, m.press(msg.String())
	}
	return m, nil
}

func (m *model) edit(msg tea.KeyPressMsg) {
	switch msg.String() {
	case "enter":
		m.filtering = false
	case "esc", "ctrl+c":
		m.filtering, m.filter = false, ""
	case "backspace":
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
		}
	default:
		m.filter += msg.Text
	}
	m.cursor = 0
}

func (m *model) press(key string) tea.Cmd {
	if k := m.confirm; k != nil && key != "ctrl+c" {
		m.confirm = nil
		if key != "y" {
			return nil
		}
		page, name := m.key(), string(m.domain.Name)
		c := m.results[page].data.(*checkup)
		m.pending[page] = true
		return func() tea.Msg { return fixed{name, page, k.ID, c.apply(m.ctx, *k)} }
	}
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup":
		m.move(-10)
	case "pgdown", "space":
		m.move(10)
	case "home", "g":
		m.move(-m.cursor)
	case "end", "G":
		m.move(1 << 20)
	case "r":
		return m.load(true)
	case "/":
		if head, _ := m.rows(); head != nil {
			m.filtering, m.filter, m.cursor = true, "", 0
		}
	case "esc", "backspace":
		if m.filter != "" {
			m.filter, m.cursor = "", 0
		} else if m.domain != nil {
			m.domain, m.cursor = nil, m.home
		}
	case "enter":
		if m.domain == nil {
			return m.open()
		}
	}
	if m.domain == nil {
		return nil
	}
	switch key {
	case "tab", "right", "l":
		return m.show((m.tab + 1) % len(tabs))
	case "shift+tab", "left", "h":
		return m.show((m.tab + len(tabs) - 1) % len(tabs))
	case "f", "enter":
		if k := m.check(); k != nil && k.change.path != "" && !m.pending[m.key()] {
			m.confirm = k
		}
	case "1", "2", "3", "4", "5", "6":
		return m.show(int(key[0] - '1'))
	case "p":
		if m.tab == tabOverview {
			m.period = (m.period + 1) % len(periods)
			return m.load(false)
		}
	}
	return nil
}

func (m *model) open() tea.Cmd {
	_, rows := m.rows()
	if m.cursor >= len(rows) {
		return nil
	}
	list, _ := m.results[""].data.([]domain)
	for i := range list {
		if string(list[i].Name) == rows[m.cursor][0] {
			m.domain, m.home = &list[i], i
		}
	}
	return m.show(tabOverview)
}

func (m *model) show(tab int) tea.Cmd {
	m.tab, m.cursor, m.filter = tab, 0, ""
	return m.load(false)
}

// check is the selected row of the Checkup tab.
func (m *model) check() *check {
	c, ok := m.results[m.key()].data.(*checkup)
	_, rows := m.rows()
	if !ok || m.cursor >= len(rows) {
		return nil
	}
	for _, k := range c.rows(false) {
		if k.Name == rows[m.cursor][1] && c.detail(k) == rows[m.cursor][3] { // Two records can share a name.
			return &k
		}
	}
	return nil
}

func (m *model) move(by int) {
	_, rows := m.rows()
	m.cursor = max(0, min(m.cursor+by, len(rows)-1))
}

// rows is the list on the current page after filtering. head is nil on pages without one.
func (m *model) rows() (head []string, rows [][]string) {
	page := m.results[m.key()]
	if page.err != nil {
		return nil, nil
	}
	switch data := page.data.(type) {
	case []domain:
		head = []string{"DOMAIN", "STATUS", "PLAN", "TYPE"}
		for _, d := range data {
			rows = append(rows, []string{string(d.Name), badge(string(d.Status), d.Status.on()), string(d.Plan.Name), string(d.Type)})
		}
	case []record:
		head = []string{"TYPE", "NAME", "VALUE", "TTL", "PROXY"}
		for _, r := range data {
			proxy := badge("dns only", false)
			if r.Cloud.on() {
				proxy = badge("proxied", true)
			}
			rows = append(rows, []string{strings.ToUpper(string(r.Type)), string(r.Name), r.target(), string(r.TTL), proxy})
		}
	case tls:
		head = []string{"CERTIFICATE", "STATUS", "KEY", "ISSUER", "EXPIRES"}
		for _, c := range data.Certificates {
			names := make([]string, len(c.Domains))
			for i, d := range c.Domains {
				names[i] = string(d)
			}
			state := badge("inactive", false)
			if c.Active.on() {
				state = badge("active", true)
			}
			rows = append(rows, []string{strings.Join(names, ", "), state, string(c.KeyType), string(c.Issuer), expiry(string(c.Expiry))})
		}
	case security:
		head = []string{"#", "RULE", "ACTION", "STATUS", "FILTER"}
		for _, r := range data.Rules {
			rows = append(rows, []string{string(r.Priority), string(r.Name), string(r.Action), onOff(r.Enabled), string(r.Filter)})
		}
	case *checkup:
		head = []string{"AREA", "CHECK", "STATUS", "RESULT"}
		for _, k := range data.rows(false) {
			rows = append(rows, []string{k.Area, k.Name, mark(k.Status, m.frame), data.detail(k)})
		}
	}
	if m.filter == "" {
		return head, rows
	}
	var found [][]string
	for _, r := range rows {
		if strings.Contains(strings.ToLower(strings.Join(r, " ")), strings.ToLower(m.filter)) {
			found = append(found, r)
		}
	}
	return head, found
}
