// Package dashboard is the read-only full-screen view opened by `vergecloud` alone.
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
)

var (
	tabs    = []string{"Overview", "DNS", "SSL/TLS", "Security", "Caching"}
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
)

type model struct {
	ctx           context.Context //nolint:containedctx // Cancels requests when the program ends.
	api           *client
	width, height int
	frame         int

	// Results are stored by page, so a late response never lands on another page.
	results map[string]result
	pending map[string]bool

	domain      *domain // nil on the domain list
	tab, period int
	cursor      int
	home        int // cursor of the domain list, restored by "back"
	filter      string
	filtering   bool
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
		results: map[string]result{}, pending: map[string]bool{},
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
		m.results[msg.key] = msg.result
		m.move(0)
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
	case "1", "2", "3", "4", "5":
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
