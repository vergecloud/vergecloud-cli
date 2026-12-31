package dashboard

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	minWidth, minHeight = 73, 20

	// Outlined letters. Dots are outside the letters, where the background shows.
	logo = "╭─╮╭─╮.╭───╮.╭────╮.╭────╮.╭───╮...╭───╮.╭─╮...╭────╮.╭─╮╭─╮.╭───╮.\n" +
		"│ ││ │.│ ╭─╯.│ ╭╮ │.│ ╭──╯.│ ╭─╯...│ ╭─╯.│ │...│ ╭╮ │.│ ││ │.│ ╭╮╰╮\n" +
		"│ ││ │.│ ╰╮..│ ╰╯╭╯.│ │╭─╮.│ ╰╮....│ │...│ │...│ ││ │.│ ││ │.│ ││ │\n" +
		"│ ╰╯ │.│ ╭╯..│ ╭╮╰╮.│ │╰╮│.│ ╭╯....│ │...│ │...│ ││ │.│ ││ │.│ ││ │\n" +
		"╰╮  ╭╯.│ ╰─╮.│ ││ │.│ ╰─╯│.│ ╰─╮...│ ╰─╮.│ ╰─╮.│ ╰╯ │.│ ╰╯ │.│ ╰╯╭╯\n" +
		".╰──╯..╰───╯.╰─╯╰─╯.╰────╯.╰───╯...╰───╯.╰───╯.╰────╯.╰────╯.╰───╯."
)

// Colours of the VergeCloud logo, also used by the command help and errors of main.
var (
	Ember = lipgloss.Color("#BD2428")
	Brand = lipgloss.Color("#E5813E")
	Amber = lipgloss.Color("#F4AB4A")
)

var (
	flame = []color.Color{Ember, lipgloss.Color("#D15534"), Brand, lipgloss.Color("#EF9B41"), Amber}
	line  = lipgloss.Color("#6B5B55")

	brand    = lipgloss.NewStyle().Foreground(Brand).Bold(true)
	bold     = lipgloss.NewStyle().Bold(true)
	dim      = lipgloss.NewStyle().Faint(true)
	rail     = lipgloss.NewStyle().Foreground(line)
	good     = lipgloss.NewStyle().Foreground(lipgloss.Green)
	info     = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	warn     = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	bad      = lipgloss.NewStyle().Foreground(lipgloss.Red)
	selected = lipgloss.NewStyle().Background(Brand).Foreground(lipgloss.Black).Bold(true)
	chip     = lipgloss.NewStyle().Background(Ember).Foreground(lipgloss.Color("#FFFFFF")).Bold(true).Padding(0, 1)
)

var cacheModes = map[text]string{"off": "○ off", "uri": "● by path", "query_string": "● by path and query string"}

func (m *model) View() tea.View {
	v := tea.NewView(m.screen())
	v.AltScreen = true
	v.WindowTitle = "VergeCloud"
	return v
}

func (m *model) screen() string {
	if m.width < minWidth || m.height < minHeight {
		return fmt.Sprintf("Make the window at least %d x %d.\nPress q to quit.", minWidth, minHeight)
	}
	w := m.width - 4
	head, footer := m.header(w), m.footer(w)
	h := m.height - lipgloss.Height(head) - lipgloss.Height(footer) - 2
	body := lipgloss.NewStyle().Height(h).MaxHeight(h).MaxWidth(w).Render(m.body(w, h))
	return lipgloss.NewStyle().Padding(0, 2).Render(head + "\n\n" + body + "\n" + footer)
}

func (m *model) header(w int) string {
	r := m.results[m.key()]
	status := ""
	switch {
	case m.pending[m.key()]:
		status = brand.Render(string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[m.frame%10])) + dim.Render(" loading")
	case !r.at.IsZero():
		status = dim.Render("updated " + r.at.Format("15:04:05"))
	}
	if m.domain == nil {
		host := strings.TrimPrefix(m.api.endpoint, "https://")
		return "\n" + banner(w) + "\n" + spread(w, dim.Render("Edge network console · "+host), status)
	}
	plan := dim.Render("  " + string(m.domain.Plan.Name))
	state := paint(badge(string(m.domain.Status), m.domain.Status.on()))
	mark := gradient("◉ VergeCloud") + rail.Render("  ›  ")
	room := w - lipgloss.Width(mark+state+plan+status) - 4
	title := mark + bold.Render(ansi.Truncate(string(m.domain.Name), max(8, room), "…")) + "  " + state + plan
	var names []string
	for i, t := range tabs {
		if i == m.tab {
			names = append(names, chip.Render(fmt.Sprintf("%d %s", i+1, t)))
		} else {
			names = append(names, dim.Render(fmt.Sprintf(" %d %s ", i+1, t)))
		}
	}
	return spread(w, title, status) + "\n\n" + strings.Join(names, " ") + "\n" + gradient(strings.Repeat("━", w))
}

func (m *model) footer(w int) string {
	if m.filtering {
		return ansi.Truncate(brand.Render("/")+m.filter+brand.Render("▏")+dim.Render("  enter keep · esc clear"), w, "…")
	}
	if m.confirm != nil {
		return brand.Render("y") + dim.Render(" apply the fix · any other key cancels")
	}
	keys := []string{"↑↓", "move", "enter", "open", "/", "filter", "r", "refresh", "q", "quit"}
	if m.domain != nil {
		keys = []string{"←→", "tabs", "r", "refresh", "esc", "back", "q", "quit"}
		if m.tab == tabOverview {
			keys = append([]string{"p", "period"}, keys...)
		} else if head, _ := m.rows(); head != nil {
			keys = append([]string{"↑↓", "move", "/", "filter"}, keys...)
		}
		if k := m.check(); k != nil && k.change.path != "" {
			keys = append([]string{"f", "fix"}, keys...)
		}
	}
	var parts []string
	for i := 1; i < len(keys); i += 2 {
		parts = append(parts, brand.Render(keys[i-1])+" "+dim.Render(keys[i]))
	}
	filter := ""
	if m.filter != "" {
		filter = brand.Render("filter: " + m.filter)
	}
	return ansi.Truncate(spread(w, strings.Join(parts, dim.Render(" · ")), filter), w, "…")
}

func (m *model) body(w, h int) string {
	r, ok := m.results[m.key()]
	if !ok {
		return ""
	}
	if r.err != nil {
		return bad.Bold(true).Render("Could not load this page") + "\n" +
			lipgloss.NewStyle().Width(w).Render(ansi.Strip(r.err.Error())) + "\n\n" + dim.Render("Press r to try again.")
	}
	switch data := r.data.(type) {
	case overview:
		return m.overview(data, w, h)
	case *checkup:
		k := m.check()
		if k == nil {
			return m.grid(w, h)
		}
		info := panel(k.Area+": "+k.Name, w, m.advice(*k, data.detail(*k), w-4, h-7)) // The grid needs 5 lines and the border 2.
		return m.grid(w, h-lipgloss.Height(info)-1) + "\n\n" + info
	case caching:
		return panel("Cache", w, fields(
			"Mode", cacheModes[data.Status],
			"Edge lifetime", string(data.MaxAge),
			"Browser lifetime", string(data.Browser),
			"Largest file", string(data.MaxSize),
			"Always online", onOff(data.Uptime),
			"Developer mode", onOff(data.Development),
		))
	case tls:
		top := panel("Encryption", w, fields(
			"HTTPS", onOff(data.Status),
			"Certificate mode", string(data.Mode),
			"Minimum TLS", string(data.Version),
			"Redirect to HTTPS", onOff(data.Redirect),
			"HSTS", onOff(data.HSTS),
			"HTTP/3 (QUIC)", onOff(data.QUIC),
		))
		return top + "\n\n" + m.grid(w, h-lipgloss.Height(top)-1)
	case security:
		packages := 0
		for _, p := range data.WAF.Packages {
			if p.Enabled.on() {
				packages++
			}
		}
		half := (w - 2) / 2
		top := lipgloss.JoinHorizontal(lipgloss.Top,
			panel("Firewall", half, fields("Status", onOff(data.Firewall.Enabled),
				"Default action", string(data.Firewall.Default), "Rules", fmt.Sprint(len(data.Rules)))), "  ",
			panel("Web application firewall", w-2-half, fields("Status", onOff(data.WAF.Enabled),
				"Mode", string(data.WAF.Mode), "Packages on", fmt.Sprintf("%d of %d", packages, len(data.WAF.Packages)))))
		return top + "\n\n" + m.grid(w, h-lipgloss.Height(top)-1)
	}
	return m.grid(w, h)
}

// advice is the full result of a check, its fix and the button that applies it.
// A result too long for h lines is cut, never the button.
func (m *model) advice(k check, detail string, w, h int) string {
	out := []string{paint(mark(k.Status, m.frame)) + "  " + detail}
	if k.Fix != "" {
		out = append(out, k.Fix)
	}
	if k.Command != "" {
		out = append(out, brand.Render(k.Command))
	}
	action := ""
	switch {
	case k.change.path == "":
	case m.confirm != nil:
		action = warn.Render("Run this on "+string(m.domain.Name)+" now?") + "  " + chip.Render("y Yes") + "  " + dim.Render("n No")
	case m.pending[m.key()]:
	case k.problem != "":
		action = chip.Render("f Try again") + "  " + bad.Render("Not applied: "+k.problem) // Button first: a long reason is cut.
	case m.applied[m.key()+k.ID] && strings.HasPrefix(k.ID, smartItem):
		action = dim.Render("Applied. The report is older; create a new one from the Smart Checker row in two minutes.")
	case m.applied[m.key()+k.ID] && k.ID != "smart-checker": // A report can be created again.
		action = dim.Render("Applied. The edge may need a moment; press r to check again.")
	default:
		action = chip.Render("f Fix")
	}
	fit := lipgloss.NewStyle().Width(w)
	text := strings.Join(out, "\n")
	if action == "" {
		return fit.MaxHeight(h).Render(text)
	}
	action = fit.MaxHeight(h - 1).Render(action)
	return fit.MaxHeight(h-lipgloss.Height(action)).Render(text) + "\n" + action
}

func (m *model) overview(o overview, w, h int) string {
	card := (w - 6) / 4
	stat := func(name, value string, s series, width int, c color.Color) string {
		content := bold.Render(value) + "\n" + bars(s.Points, width-4, 1, []color.Color{c})
		if s.Err != nil {
			content = dim.Render("unavailable") + "\n"
		}
		return panel(name, width, content)
	}
	cards := lipgloss.JoinHorizontal(lipgloss.Top,
		stat("Requests", count(o.Requests.Total), o.Requests, card, flame[2]), "  ",
		stat("Visitors", count(o.Visitors.Total), o.Visitors, card, flame[3]), "  ",
		stat("Response", fmt.Sprintf("%.0f ms", o.Latency.Total*1000), o.Latency, card, flame[4]), "  ",
		stat("Attacks", count(o.Attacks.Total), o.Attacks, w-6-3*card, flame[0]))

	var chips []string
	for i, p := range periods {
		if i == m.period {
			chips = append(chips, brand.Render("["+p+"]"))
		} else {
			chips = append(chips, dim.Render(" "+p+" "))
		}
	}
	top := spread(w, m.flow(w-20), strings.Join(chips, "")) + "\n\n" + cards

	const side = 32
	left := w - side - 2
	rows := max(3, h-lipgloss.Height(top)-2)
	chart := dim.Render("No traffic in this period")
	switch {
	case o.Requests.Err != nil:
		chart = dim.Render("unavailable")
	case o.Requests.Total > 0 && len(o.Requests.Points) > 0:
		points := o.Requests.Points
		peak := 0.0
		for _, p := range points {
			peak = max(peak, p.Total)
		}
		layout := "Jan 2"
		if periods[m.period] == "24h" {
			layout = "15:04"
		}
		chart = bars(points, left-4, rows-1, flame) + "\n" + spread(left-4, dim.Render(date(points[0].Date, layout)),
			dim.Render("peak "+count(peak)+" · "+date(points[len(points)-1].Date, layout)))
	}

	var codes []string
	for i, s := range []lipgloss.Style{good, info, warn, bad} {
		share := o.Codes[i] / max(o.Requests.Total, 1)
		codes = append(codes, spread(side-4,
			s.Bold(true).Render(fmt.Sprintf("%dxx", i+2))+dim.Render(" "+[]string{"success", "redirect", "client error", "server error"}[i]),
			fmt.Sprintf("%.1f%%", share*100)))
		if rows >= 8 { // Short windows only have room for the numbers.
			full := min(side-4, int(math.Round(share*(side-4))))
			codes = append(codes, s.Render(strings.Repeat("━", full))+rail.Render(strings.Repeat("─", side-4-full)))
		}
	}
	if o.Requests.Err != nil {
		codes = []string{dim.Render("unavailable")}
	}
	fit := lipgloss.NewStyle().Height(rows).MaxHeight(rows)
	return top + "\n" + lipgloss.JoinHorizontal(lipgloss.Top,
		panel("Requests over time", left, fit.Render(chart)), "  ",
		panel("Status codes", side, fit.Render(strings.Join(codes, "\n"))))
}

// flow draws requests travelling from visitors through the edge to the origin.
// It is decoration, not live traffic.
func (m *model) flow(w int) string {
	pipe := func(n, offset int) string {
		colors := lipgloss.Blend1D(max(n, 2), flame...)
		var b strings.Builder
		for i := range n {
			if (i-m.frame-offset)%9 == 0 {
				b.WriteString(lipgloss.NewStyle().Foreground(colors[i]).Render("●"))
			} else {
				b.WriteString(rail.Render("─"))
			}
		}
		return b.String()
	}
	n := max(4, min(24, (w-36)/2))
	return bold.Render("Visitors") + " " + pipe(n, 0) + " " + gradient("◉ VergeCloud edge") + " " + pipe(n, 4) + " " + bold.Render("Origin")
}

// grid draws the rows of the current page around the cursor.
func (m *model) grid(w, h int) string {
	head, rows := m.rows()
	if len(rows) == 0 {
		if m.filter != "" {
			return dim.Render("Nothing matches the filter.")
		}
		return dim.Render("Nothing here yet.")
	}
	widths := make([]int, len(head))
	total := 2 * len(head)
	for i := range head {
		widths[i] = lipgloss.Width(head[i])
		for _, r := range rows {
			widths[i] = max(widths[i], lipgloss.Width(r[i]))
		}
		total += widths[i]
	}
	for i := 0; total < w; i++ { // Share spare room between the columns.
		widths[i%len(widths)]++
		total++
	}
	for ; total > w; total-- { // Take from the widest column until the table fits.
		widest := 0
		for i := range widths {
			if widths[i] > widths[widest] {
				widest = i
			}
		}
		widths[widest]--
	}
	cells := func(row []string, style func(string) string) string {
		var b strings.Builder
		for i, c := range row {
			c = ansi.Truncate(c, widths[i], "…")
			b.WriteString(" " + style(c) + strings.Repeat(" ", widths[i]-lipgloss.Width(c)+1))
		}
		return b.String()
	}
	size := max(1, h-3)
	first := max(0, min(m.cursor-size/2, len(rows)-size))
	out := []string{
		cells(head, func(s string) string { return brand.Render(s) }),
		rail.Render(strings.Repeat("─", w)),
	}
	for i := first; i < min(len(rows), first+size); i++ {
		if i == m.cursor {
			out = append(out, selected.Render(cells(rows[i], func(s string) string { return s })))
		} else {
			out = append(out, cells(rows[i], paint))
		}
	}
	return strings.Join(append(out, dim.Render(fmt.Sprintf(" %d of %d", m.cursor+1, len(rows)))), "\n")
}

// bars draws a column chart. The colours run from the bottom to the top.
func bars(points []point, w, h int, colors []color.Color) string {
	if len(points) == 0 || w < 1 {
		return ""
	}
	// Merge neighbours by their highest value when there are more points than columns.
	values := make([]float64, min(len(points), w))
	peak := 0.0
	for i, p := range points {
		j := i * len(values) / len(points)
		values[j] = max(values[j], p.Total)
		peak = max(peak, p.Total)
	}
	ramp := colors
	if len(colors) > 1 {
		ramp = lipgloss.Blend1D(max(h, 2), colors...)
	}
	gap := 0
	if w/len(values) > 1 {
		gap = 1
	}
	blocks := []rune(" ▁▂▃▄▅▆▇█")
	rows := make([]string, h)
	for y := range h {
		var b strings.Builder
		for i, v := range values {
			level := 0
			if v > 0 {
				level = max(1, int(math.Round(v/peak*float64(h*8)))) - y*8
			}
			size := (i+1)*w/len(values) - i*w/len(values) - gap
			b.WriteString(strings.Repeat(string(blocks[max(0, min(8, level))]), size) + strings.Repeat(" ", gap))
		}
		rows[h-1-y] = lipgloss.NewStyle().Foreground(ramp[min(y, len(ramp)-1)]).Render(b.String())
	}
	return strings.Join(rows, "\n")
}

// panel is a rounded box, w wide, with its title in the top border.
func panel(title string, w int, content string) string {
	title = ansi.Truncate(title, w-6, "…")
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder(), false, true, true, true).
		BorderForeground(line).Padding(0, 1).Width(w).Render(content)
	return rail.Render("╭─ ") + brand.Render(title) + rail.Render(" "+strings.Repeat("─", w-5-lipgloss.Width(title))+"╮") + "\n" + box
}

func fields(pairs ...string) string {
	var out []string
	for i := 1; i < len(pairs); i += 2 {
		value := pairs[i]
		if value == "" {
			value = "–"
		}
		out = append(out, dim.Render(fmt.Sprintf("%-19s", pairs[i-1]))+paint(value))
	}
	return strings.Join(out, "\n")
}

// gradient colours text from left to right with the logo's gradient.
func gradient(s string) string {
	rows := strings.Split(s, "\n")
	colors := lipgloss.Blend1D(max(2, lipgloss.Width(s)), flame...)
	for i, row := range rows {
		var b strings.Builder
		for x, r := range []rune(row) {
			b.WriteString(lipgloss.NewStyle().Foreground(colors[min(x, len(colors)-1)]).Bold(true).Render(string(r)))
		}
		rows[i] = b.String()
	}
	return strings.Join(rows, "\n")
}

// banner is a field of characters, w wide, with the hollow name in the middle.
func banner(w int) string {
	const noise = "0123456789abcdef" // No symbols, as some fonts join pairs like "=>".
	name := strings.Split(logo, "\n")
	size := lipgloss.Width(logo)
	left := (w - size) / 2
	colors := lipgloss.Blend1D(size, flame...)
	field := rail.Faint(true)
	rows := make([]string, len(name)+2)
	for y := range rows {
		var letters []rune
		if y > 0 && y <= len(name) {
			letters = []rune(name[y-1])
		}
		var b strings.Builder
		for x := range w {
			if i := x - left; i >= 0 && i < len(letters) && letters[i] != '.' {
				b.WriteString(lipgloss.NewStyle().Foreground(colors[i]).Bold(true).Render(string(letters[i])))
				continue
			}
			// Scattered, but the same on every frame.
			n := uint32(x+1)*2654435761 ^ uint32(y+1)*2246822519
			n = (n ^ n>>15) * 3266489917
			b.WriteString(field.Render(string(noise[n>>28])))
		}
		rows[y] = b.String()
	}
	return strings.Join(rows, "\n")
}

func spread(w int, left, right string) string {
	return left + strings.Repeat(" ", max(1, w-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

func badge(s string, on bool) string {
	if on {
		return "● " + s
	}
	return "○ " + s
}

func onOff(t text) string {
	if t.on() {
		return "● on"
	}
	return "○ off"
}

// paint colours a badge by its state and leaves other text alone.
func paint(s string) string {
	switch {
	case strings.HasPrefix(s, "● "), strings.HasPrefix(s, "✓ "):
		return good.Render(s)
	case s == "○ off", s == "○ inactive", s == "○ dns only", s == "○ skipped":
		return dim.Render(s)
	case strings.HasPrefix(s, "✗ "):
		return bad.Bold(true).Render(s)
	case strings.HasSuffix(s, " checking"):
		return brand.Render(s)
	case strings.HasPrefix(s, "○ "), strings.HasPrefix(s, "! "):
		return warn.Render(s)
	}
	return s
}

func count(n float64) string {
	switch {
	case n >= 1e9:
		return fmt.Sprintf("%.1fB", n/1e9)
	case n >= 1e6:
		return fmt.Sprintf("%.1fM", n/1e6)
	case n >= 1e4:
		return fmt.Sprintf("%.1fK", n/1e3)
	}
	return fmt.Sprintf("%.0f", n)
}

func parseTime(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, time.DateTime, time.DateOnly} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func date(t text, layout string) string {
	if d, ok := parseTime(string(t)); ok {
		return d.Local().Format(layout)
	}
	return string(t)
}

func expiry(s string) string {
	t, ok := parseTime(s)
	if !ok {
		return s
	}
	switch days := int(time.Until(t).Hours() / 24); {
	case time.Now().After(t):
		return "○ expired " + t.Format(time.DateOnly)
	case days < 21:
		return fmt.Sprintf("○ in %d days", days)
	default:
		return fmt.Sprintf("%s (%d days)", t.Format(time.DateOnly), days)
	}
}
