package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// ErrDifferent sets the exit code after a list of differences.
var ErrDifferent = errors.New("the settings differ")

// ponytail: settings only. DNS records and page rules need matching without IDs and hostnames.
var groups = []struct{ name, path, title string }{
	{"ssl", "/ssl/%s", "SSL/TLS"},
	{"waf", "/waf/%s/settings", "WAF"},
	{"firewall", "/firewall/%s/settings", "Firewall"},
	{"caching", "/caching/%s", "Caching"},
}

// labels name the settings whose API name does not explain itself. See label for the rest.
var labels = map[string]string{
	"ssl.ssl_status":                  "HTTPS",
	"ssl.certificate_mode":            "Certificate mode",
	"ssl.certificate_key_type":        "Certificate key",
	"ssl.tls_version":                 "Minimum TLS",
	"ssl.fingerprint_status":          "TLS fingerprinting",
	"ssl.hsts_status":                 "HSTS",
	"ssl.hsts_max_age":                "HSTS lifetime",
	"ssl.hsts_subdomain":              "HSTS for subdomains",
	"ssl.hsts_preload":                "HSTS preload",
	"ssl.https_redirect":              "Redirect to HTTPS",
	"ssl.replace_http":                "Rewrite HTTP links",
	"ssl.quic_status":                 "HTTP/3 (QUIC)",
	"ssl.verify_sni":                  "Verify SNI",
	"firewall.is_enabled":             "Status",
	"firewall.verify_sni":             "Verify SNI",
	"waf.is_enabled":                  "Status",
	"caching.cache_status":            "Mode",
	"caching.cache_max_age":           "Edge lifetime",
	"caching.cache_page_any":          "Lifetime for any status",
	"caching.cache_browser":           "Browser lifetime",
	"caching.cache_max_size":          "Largest file",
	"caching.cache_consistent_uptime": "Always online",
	"caching.cache_scheme":            "Separate HTTP and HTTPS",
	"caching.cache_args":              "Use query string",
	"caching.cache_arg":               "Query parameter in key",
	"caching.cache_cookie":            "Cookie in key",
}

// notSettings are fields that belong to one domain or describe a WAF package.
var notSettings = []string{"certificates", "orders", "id", "name", "provider", "params_schema"}

type difference struct {
	Setting string    `json:"setting"`
	Values  [2]string `json:"values"` // Empty when the domain does not have the setting.
}

// flatten stores every value under its path, such as waf.packages.comodo.is_enabled.
func flatten(out map[string]string, path string, v any) {
	switch v := v.(type) {
	case map[string]any:
		for key, item := range v {
			if !slices.Contains(notSettings, key) {
				flatten(out, path+"."+key, item)
			}
		}
		return
	case []any:
		var list []string
		for _, item := range v {
			if m, ok := item.(map[string]any); ok && m["id"] != nil {
				flatten(out, fmt.Sprintf("%s.%v", path, m["id"]), m)
				continue
			}
			raw, _ := json.Marshal(item)
			list = append(list, string(raw))
		}
		if len(list) > 0 || len(v) == 0 && path != "waf.packages" { // Packages have rows of their own.
			slices.Sort(list) // The API lists are sets.
			out[clean(path)] = clean("[" + strings.Join(list, ", ") + "]")
		}
		return
	case string:
		if v != "" && v != "null" { // Quoted below, so it differs from an unset value.
			out[clean(path)] = clean(v)
			return
		}
	}
	raw, _ := json.Marshal(v)
	out[clean(path)] = clean(string(raw))
}

// diff compares the settings of two domains. It fails when any of them cannot be read.
func diff(ctx context.Context, api *client, domains []string) ([]difference, error) {
	data := make([]any, 2*len(groups))
	errs := make([]error, len(data))
	var wg sync.WaitGroup
	for i := range data {
		wg.Go(func() {
			name, g := domains[i%2], groups[i/2]
			if err := api.get(ctx, fmt.Sprintf(g.path, url.PathEscape(name)), &data[i]); err != nil {
				errs[i] = fmt.Errorf("%s settings of %s: %w", g.name, name, err)
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	list := []difference{}
	for i, g := range groups {
		list = append(list, compare(g.name, data[2*i], data[2*i+1])...)
	}
	return list, nil
}

// compare lists the values under path that differ, sorted by setting.
func compare(path string, from, to any) []difference {
	a, b := map[string]string{}, map[string]string{}
	flatten(a, path, from)
	flatten(b, path, to)
	var keys []string
	for key := range a {
		keys = append(keys, key)
	}
	for key := range b {
		if _, ok := a[key]; !ok {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	var list []difference
	for _, key := range keys {
		if a[key] != b[key] {
			list = append(list, difference{key, [2]string{a[key], b[key]}})
		}
	}
	return list
}

// label is a setting for people. New API fields read well enough without an entry in labels.
func label(setting string) string {
	if name, ok := labels[setting]; ok {
		return name
	}
	_, name, _ := strings.Cut(setting, ".")
	prefix := ""
	if rest, ok := strings.CutPrefix(name, "packages."); ok {
		if id, field, ok := strings.Cut(rest, "."); ok {
			if field == "is_enabled" {
				return id + " package"
			}
			prefix, name = id+": ", strings.TrimPrefix(field, "params.")
		}
	}
	name = strings.NewReplacer("_", " ", ".", " ").Replace(strings.TrimPrefix(name, "cache_"))
	if prefix == "" && name != "" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	return prefix + name
}

// show is a value for people. Of a list it only names what the other domain lacks.
func show(setting, value, other string) string {
	switch value {
	case "":
		return "–"
	case `""`, "null":
		return "not set"
	case "[]":
		return "none"
	case "true", "false":
		return onOff(text(value))
	}
	if setting == "caching.cache_status" {
		return cmp.Or(cacheModes[text(value)], value)
	}
	if n, err := strconv.ParseFloat(value, 64); err == nil && n >= 1<<20 && setting == "caching.cache_max_size" {
		return strconv.FormatFloat(n/(1<<20), 'f', -1, 64) + " MB"
	}
	var mine, others []any
	if json.Unmarshal([]byte(value), &mine) != nil {
		return value
	}
	_ = json.Unmarshal([]byte(other), &others)
	var extra []string
	for _, item := range mine {
		if s := fmt.Sprint(item); !slices.ContainsFunc(others, func(o any) bool { return fmt.Sprint(o) == s }) {
			extra = append(extra, s)
		}
	}
	total := fmt.Sprintf("%d entries", len(mine))
	if len(mine) == 1 {
		total = "1 entry"
	}
	if len(extra) == 0 {
		return total
	}
	return total + ", only here: " + few(extra)
}

// diffTable draws the differences for a terminal.
func diffTable(list []difference, domains []string, width int) string {
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(rail).
		Headers("Area", "Setting", domains[0], domains[1]).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle()
			if row == table.HeaderRow {
				s = brand
			} else if col == 0 {
				s = bold
			}
			return s.Padding(0, 1)
		})
	// One row is enough for a WAF package that only one domain has.
	single := map[string]bool{}
	for _, d := range list {
		if name, ok := strings.CutSuffix(d.Setting, ".is_enabled"); ok && slices.Contains(d.Values[:], "") {
			single[name] = true
		}
	}
	var totals []string
	rows := 0
	for _, g := range groups {
		n := 0
		for _, d := range list {
			if !strings.HasPrefix(d.Setting, g.name+".") {
				continue
			}
			if parts := strings.SplitN(d.Setting, ".", 4); len(parts) == 4 && parts[3] != "is_enabled" && single[strings.Join(parts[:3], ".")] {
				continue
			}
			area := g.title
			if n > 0 {
				area = ""
			}
			n++
			values := [2]string{show(d.Setting, d.Values[0], d.Values[1]), show(d.Setting, d.Values[1], d.Values[0])}
			for i, v := range d.Values {
				if v == "" && strings.HasSuffix(d.Setting, ".is_enabled") {
					values[i] = "not installed"
				}
			}
			t.Row(area, label(d.Setting), paint(values[0]), paint(values[1]))
		}
		rows += n
		if n > 0 {
			totals = append(totals, fmt.Sprintf("%d %s", n, g.title))
		} else {
			totals = append(totals, g.title+" equal")
		}
	}
	title := gradient("◉ VergeCloud") + rail.Render("  ›  ") + bold.Render(domains[0]) + brand.Render("  ⇄  ") + bold.Render(domains[1]) + dim.Render("  diff")
	if len(list) == 0 {
		return title + "\n" + good.Bold(true).Render("✓ No differences") + dim.Render(" · "+strings.Join(totals, " · "))
	}
	out := t.String()
	if lipgloss.Width(out) > width {
		out = t.Width(width).String()
	}
	verdict := "1 difference"
	if rows > 1 {
		verdict = fmt.Sprintf("%d differences", rows)
	}
	return title + "\n" + out + "\n" + warn.Bold(true).Render(verdict) + dim.Render(" · "+strings.Join(totals, " · "))
}

// DiffCommand compares the settings of two domains.
func DiffCommand(authorize func(*http.Request) error) *cobra.Command {
	return &cobra.Command{
		Use:   "diff <domain> <other-domain>",
		Short: "Compare the settings of two domains",
		Long: "Compare the SSL, WAF, firewall and caching settings of two domains and list the differences.\n" +
			"It is read-only and leaves out certificates, rules and DNS records. The exit code is 1 when the settings differ.",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeDomains(authorize, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			format, _ := cmd.Flags().GetString("output")
			if format != "table" && format != "json" {
				return fmt.Errorf("invalid --output %q: use table or json", format)
			}
			list, err := diff(cmd.Context(), newClient(authorize), args)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			width, _, sizeErr := term.GetSize(int(os.Stdout.Fd()))
			switch {
			case format == "json":
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				enc.SetEscapeHTML(false)
				err = enc.Encode(map[string]any{"data": map[string]any{"domains": args, "differences": list}})
			case out == os.Stdout && sizeErr == nil:
				_, err = lipgloss.Fprintln(out, diffTable(list, args, width))
			case len(list) == 0:
				_, err = fmt.Fprintln(out, "No differences.")
			default:
				t := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
				_, _ = fmt.Fprintf(t, "SETTING\t%s\t%s\n", args[0], args[1])
				for _, d := range list {
					for i, v := range d.Values {
						if v == "" {
							d.Values[i] = "(none)"
						}
					}
					_, _ = fmt.Fprintf(t, "%s\t%s\t%s\n", d.Setting, d.Values[0], d.Values[1])
				}
				err = t.Flush()
			}
			if err == nil && len(list) > 0 {
				return ErrDifferent
			}
			return err
		},
	}
}
