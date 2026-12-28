// Code generated from the OpenAPI spec. DO NOT EDIT.

package cdn

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"golang.org/x/term"
)

const (
	maxColumns = 6
	maxCell    = 40 // on a terminal; piped output is never cut
)

var (
	// columns are the fields worth a table column, most useful first. A narrow
	// terminal drops columns from the end.
	columns = []string{"name", "domain", "title", "type", "url", "url_pattern", "value", "address", "action", "method",
		"status", "is_enabled", "enabled", "active", "plan", "priority", "ttl", "cloud", "filter_expr", "description"}
	// noise are references of no use to a reader; -o json has them.
	noise    = []string{"account_id", "domain_id", "organization_id", "plan_id", "user_id"}
	acronyms = []string{"api", "cname", "dns", "hsts", "http", "https", "id", "ip", "ns", "sni", "ssl", "tls", "ttl", "url", "waf"}
	envelope = []string{"data", "links", "meta", "message", "status", "success"}

	// brand is the middle of the logo gradient, readable on light and dark
	// terminals. States use the terminal's own palette.
	brand  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5813E"))
	dim    = lipgloss.NewStyle().Faint(true)
	green  = state(lipgloss.Green)
	yellow = state(lipgloss.Yellow)
	red    = state(lipgloss.Red)
	states = map[string]lipgloss.Style{
		"active": green, "enabled": green, "healthy": green, "on": green, "success": green, "yes": green,
		"disabled": dim, "inactive": dim, "no": dim, "off": dim,
		"moved": yellow, "pending": yellow, "warning": yellow,
		"error": red, "expired": red, "failed": red, "unhealthy": red,
	}
)

func state(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// object is a JSON object that keeps the API's field order.
type object struct {
	keys   []string
	fields map[string]any
}

func parse(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing data")
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('['):
		list := []any{}
		for dec.More() {
			v, err := parseValue(dec)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		_, err = dec.Token()
		return list, err
	case json.Delim('{'):
		obj := object{fields: map[string]any{}}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := parseValue(dec)
			if err != nil {
				return nil, err
			}
			name := key.(string)
			if _, dup := obj.fields[name]; !dup {
				obj.keys = append(obj.keys, name)
			}
			obj.fields[name] = v
		}
		_, err = dec.Token()
		return obj, err
	}
	return tok, nil
}

// printer collects styled output; lipgloss.Fprint drops the styles that the
// destination does not support, all of them when it is not a terminal.
type printer struct {
	strings.Builder
	width int // 0 when not a terminal
}

func newPrinter(w io.Writer) *printer {
	p := &printer{}
	if f, ok := w.(*os.File); ok && isTerminal(f) {
		p.width, _, _ = term.GetSize(int(f.Fd()))
	}
	return p
}

// badge marks a known state with a coloured dot on a terminal.
func (p *printer) badge(s string) string {
	style, ok := states[strings.ToLower(s)]
	if !ok || p.width == 0 {
		return s
	}
	if style.GetFaint() {
		return style.Render("○ " + s)
	}
	return style.Render("● " + s)
}

// response prints a successful response for people: a table for lists, labelled
// lines for one object. key is the field that identifies a list row.
func (p *printer) response(v any, key string, hasPage bool) {
	message, meta := "", object{}
	if obj, ok := v.(object); ok && !slices.ContainsFunc(obj.keys, func(k string) bool { return !slices.Contains(envelope, k) }) {
		data, hasData := obj.fields["data"]
		_, hasMessage := obj.fields["message"]
		if hasData || hasMessage {
			message = text("message", obj.fields["message"])
			meta, _ = obj.fields["meta"].(object)
			v = data
		}
	}
	list, isList := v.([]any)
	switch {
	case isList && len(list) == 0:
		p.WriteString("No results.\n")
	case !empty(v):
		p.value(v, key)
	case message == "":
		message = "Done."
	}
	if isList {
		p.pages(meta, hasPage)
	}
	if message != "" {
		if p.width > 0 {
			message = green.Render("✓ " + message)
		}
		p.WriteString(message + "\n")
	}
}

func (p *printer) pages(meta object, hasPage bool) {
	number := func(name string) int64 {
		n, _ := meta.fields[name].(json.Number)
		i, _ := n.Int64()
		return i
	}
	page, last, total := number("current_page"), number("last_page"), number("total")
	if last < 2 {
		return
	}
	line := fmt.Sprintf("Page %d of %d (%d total)", page, last, total)
	if hasPage && page < last {
		line += fmt.Sprintf(", next: --page %d", page+1)
	}
	p.WriteString("\n" + dim.Render(line) + "\n")
}

func (p *printer) value(v any, key string) {
	switch v := v.(type) {
	case object:
		p.details(v)
	case []any:
		p.table(v, key)
	default:
		p.WriteString(text("", v) + "\n")
	}
}

// details prints one line per non-empty field, most useful first and dates last,
// then nested data as titled sections.
func (p *printer) details(obj object) {
	var lines, sections []string
	width := 0
	rank := func(k string) int {
		if i := slices.Index(columns, k); i >= 0 {
			return i
		}
		if strings.HasSuffix(k, "_at") {
			return len(columns) + 1
		}
		return len(columns)
	}
	keys := slices.Clone(obj.keys)
	slices.SortStableFunc(keys, func(a, b string) int { return rank(a) - rank(b) })
	for _, k := range keys {
		v := obj.fields[k]
		repeated := k == "domain" && text(k, v) == text("name", obj.fields["name"])
		if empty(v) || repeated || slices.Contains(noise, k) {
			continue
		}
		if nested(v) {
			sections = append(sections, k)
			continue
		}
		lines = append(lines, k)
		width = max(width, utf8.RuneCountInString(label(k)))
	}
	for _, k := range lines {
		s, v := text(k, obj.fields[k]), obj.fields[k]
		if raw, ok := v.(string); ok && strings.Contains(strings.TrimSpace(raw), "\n") {
			s = "\n" + multiline(raw) // certificates and keys stay copyable
		}
		p.WriteString(dim.Render(pad(label(k), width)) + "  " + p.badge(s) + "\n")
	}
	for i, k := range sections {
		if i > 0 || len(lines) > 0 {
			p.WriteByte('\n')
		}
		p.WriteString(brand.Render(label(k)) + "\n")
		p.value(obj.fields[k], "id")
	}
}

func (p *printer) table(list []any, key string) {
	var rows []object
	for _, v := range list {
		if row, ok := v.(object); ok {
			rows = append(rows, row)
		}
	}
	if len(rows) != len(list) {
		for _, v := range list {
			p.WriteString(text("", v) + "\n")
		}
		return
	}

	names := pick(rows, key)
	if len(names) == 0 {
		fmt.Fprintf(p, "%d results without a summary, use -o json to see them.\n", len(rows))
		return
	}
	var cols [][]string // header first
	var widths []int
	total := 1 // the left border
	for _, name := range names {
		col := []string{strings.ToUpper(label(name))}
		for _, row := range rows {
			s := text(name, row.fields[name])
			if r := []rune(s); p.width > 0 && name != key && len(r) > maxCell {
				s = string(r[:maxCell-1]) + "…"
			}
			col = append(col, p.badge(s))
		}
		width := 0
		for _, s := range col {
			width = max(width, lipgloss.Width(s))
		}
		// A boxed column takes two spaces of padding and a border.
		if len(cols) > 0 && p.width > 0 && total+width+3 > p.width {
			break
		}
		cols, widths = append(cols, col), append(widths, width)
		total += width + 3
	}
	if total <= p.width { // else not even the key fits in a box
		p.box(cols)
		return
	}
	for r := range len(rows) + 1 {
		var line, rule strings.Builder
		for c, col := range cols {
			line.WriteString(pad(col[r], widths[c]))
			rule.WriteString(strings.Repeat("─", widths[c]))
			if c < len(cols)-1 {
				line.WriteString("  ")
				rule.WriteString("  ")
			}
		}
		p.WriteString(strings.TrimRight(line.String(), " ") + "\n")
		if r == 0 {
			p.WriteString(rule.String() + "\n")
		}
	}
}

// box draws the table for a terminal.
func (p *printer) box(cols [][]string) {
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(dim).Wrap(false).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return brand.Padding(0, 1)
			}
			return lipgloss.NewStyle().Padding(0, 1)
		})
	for r := range cols[0] {
		row := make([]string, len(cols))
		for c, col := range cols {
			row[c] = col[r]
		}
		if r == 0 {
			t.Headers(row...)
		} else {
			t.Row(row...)
		}
	}
	p.WriteString(t.String() + "\n")
}

// pick chooses the table columns: the key, then the known useful fields. Rows with
// few of those (charts, statistics) show their other plain fields instead.
func pick(rows []object, key string) []string {
	var all, picked []string
	for _, row := range rows {
		for _, k := range row.keys {
			if !slices.Contains(all, k) {
				all = append(all, k)
			}
		}
	}
	same := func(a, b string) bool {
		return !slices.ContainsFunc(rows, func(r object) bool { return text(a, r.fields[a]) != text(b, r.fields[b]) })
	}
	add := func(name string) {
		blank := !slices.ContainsFunc(rows, func(r object) bool { return text(name, r.fields[name]) != "" })
		repeated := slices.ContainsFunc(picked, func(p string) bool {
			return p == name || (slices.Contains(columns[:3], name) && same(p, name))
		})
		if len(picked) < maxColumns && !blank && !repeated {
			picked = append(picked, name)
		}
	}
	add(key)
	for _, name := range columns {
		add(name)
	}
	if len(picked) < 4 {
		for _, name := range all {
			isNested := slices.ContainsFunc(rows, func(r object) bool { return nested(r.fields[name]) })
			if !isNested && !strings.HasSuffix(name, "_id") && !strings.HasSuffix(name, "_at") {
				add(name)
			}
		}
	}
	if len(picked) == 0 {
		for _, name := range all {
			if !slices.Contains(noise, name) {
				add(name)
			}
		}
	}
	return picked
}

func empty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return !slices.ContainsFunc(v, func(e any) bool { return !empty(e) })
	case object:
		return !slices.ContainsFunc(v.keys, func(k string) bool { return !empty(v.fields[k]) })
	}
	return false
}

// nested reports whether v needs its own section; an object with a name is shown by it.
func nested(v any) bool {
	switch v := v.(type) {
	case object:
		return empty(v.fields["name"])
	case []any:
		return slices.ContainsFunc(v, func(e any) bool {
			switch e.(type) {
			case object, []any:
				return true
			}
			return false
		})
	}
	return false
}

// text is a one-line form of any value, safe to print on a terminal.
func text(name string, v any) string {
	switch v := v.(type) {
	case bool:
		words := [2]string{"no", "yes"}
		if strings.HasSuffix(name, "status") {
			words = [2]string{"off", "on"}
		}
		if v {
			return words[1]
		}
		return words[0]
	case json.Number:
		return v.String()
	case string:
		isDate := name == "date" || strings.HasSuffix(name, "_at") || strings.HasSuffix(name, "_date")
		if t, err := time.Parse(time.RFC3339, v); err == nil && isDate {
			return t.UTC().Format("2006-01-02 15:04 UTC")
		}
		return strings.TrimSpace(strings.ReplaceAll(multiline(v), "\n", " "))
	case []any:
		var parts []string
		for _, e := range v {
			if s := text("", e); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	case object:
		for _, k := range append([]string{"name"}, v.keys...) {
			if !empty(v.fields[k]) {
				return text(k, v.fields[k])
			}
		}
	}
	return ""
}

// multiline replaces everything but printable text and newlines, so that API
// values cannot send escape sequences to the terminal.
func multiline(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\r':
			return -1
		case r == '\n' || unicode.IsPrint(r):
			return r
		}
		return ' '
	}, s)
}

func label(name string) string {
	words := strings.Fields(strings.ReplaceAll(strings.TrimPrefix(text("", name), "is_"), "_", " "))
	for i, w := range words {
		if slices.Contains(acronyms, w) {
			words[i] = strings.ToUpper(w)
		}
	}
	s := strings.Join(words, " ")
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

// apiError turns an error response into its message and field errors.
func apiError(status int, raw []byte) error {
	v, _ := parse(raw)
	obj, _ := v.(object)
	message := text("", obj.fields["message"])
	if message == "" {
		return fmt.Errorf("API error (status %d): %s", status, multiline(string(raw)))
	}
	for _, name := range []string{"details", "errors"} {
		switch v := obj.fields[name].(type) {
		case []any:
			for _, e := range v {
				message += "\n  " + text("", e)
			}
		case object:
			for _, k := range v.keys {
				message += "\n  " + text("", k) + ": " + text("", v.fields[k])
			}
		}
	}
	return fmt.Errorf("API error (status %d): %s", status, message)
}
