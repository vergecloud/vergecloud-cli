package dashboard

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// backup is the file of cdn export. The settings and records are as the API sends them.
type backup struct {
	Version  int                       `json:"version"`
	Domain   string                    `json:"domain"`
	Exported time.Time                 `json:"exported_at"`
	Settings map[string]map[string]any `json:"settings"` // By the name of the group.
	Records  []map[string]any          `json:"records"`
}

const backupVersion = 1

// writable are the settings the API accepts. It refuses or ignores the other fields.
var writable = map[string][]string{
	"ssl": {"ssl_status", "certificate_key_type", "tls_version", "fingerprint_status", "hsts_status", "hsts_max_age",
		"hsts_subdomain", "hsts_preload", "https_redirect", "replace_http", "quic_status", "verify_sni"},
	"waf":      {"mode", "log_redaction"},
	"firewall": {"default_action", "default_action_details", "verify_sni", "skip_global_whitelist", "skip_global_firewall"},
	"caching": {"cache_consistent_uptime", "cache_developer_mode", "cache_max_size", "cache_status", "cache_max_age", "cache_page_any",
		"cache_browser", "cache_bypass_on_cookie", "cache_scheme", "cache_args", "cache_arg", "cache_cookie"},
}

var (
	packageFields = []string{"is_enabled", "params", "disabled_rulesets", "disabled_rules"}
	recordFields  = []string{"type", "name", "value", "ttl", "cloud", "upstream_https", "ip_filter_mode"}
)

func export(ctx context.Context, api *client, name string) (backup, error) {
	b := backup{Version: backupVersion, Domain: name, Exported: time.Now().UTC().Truncate(time.Second), Settings: map[string]map[string]any{}}
	path := url.PathEscape(name)
	data := make([]map[string]any, len(groups))
	errs := make([]error, len(groups)+1)
	var wg sync.WaitGroup
	for i, g := range groups {
		wg.Go(func() {
			if err := api.get(ctx, fmt.Sprintf(g.path, path), &data[i]); err != nil {
				errs[i] = fmt.Errorf("%s settings: %w", g.name, err)
			}
		})
	}
	wg.Go(func() {
		var err error
		if b.Records, err = all[map[string]any](ctx, api, "/dns/"+path+"/records"); err != nil {
			errs[len(groups)] = fmt.Errorf("DNS records: %w", err)
		}
	})
	wg.Wait()
	for i, g := range groups {
		b.Settings[g.name] = data[i]
	}
	delete(b.Settings["ssl"], "certificates")
	delete(b.Settings["ssl"], "orders")
	return b, errors.Join(errs...)
}

// readBackup reads a file that people may have edited.
func readBackup(file string) (backup, error) {
	var b backup
	raw, err := os.ReadFile(file) //nolint:gosec // The user names the file.
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return b, fmt.Errorf("%s is not a file of cdn export: %w", file, err)
	}
	if b.Version != backupVersion || b.Domain == "" {
		return b, fmt.Errorf("%s is not a file of cdn export, or needs another version of vergecloud", file)
	}
	return b, nil
}

// step is one request of a restore, with the rows that explain it.
type step struct {
	name string
	rows [][]string // Area, setting, now, backup.
	change
}

func pick(from map[string]any, fields []string) map[string]any {
	out := map[string]any{}
	for _, f := range fields {
		if v, ok := from[f]; ok {
			out[f] = v
		}
	}
	return out
}

func body(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func settingRows(area string, list []difference) [][]string {
	var rows [][]string
	for _, d := range list {
		rows = append(rows, []string{area, label(d.Setting), show(d.Setting, d.Values[0], d.Values[1]), show(d.Setting, d.Values[1], d.Values[0])})
	}
	return rows
}

func packages(settings map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	list, _ := settings["packages"].([]any)
	for _, item := range list {
		if p, ok := item.(map[string]any); ok && p["id"] != nil {
			out[fmt.Sprint(p["id"])] = p
		}
	}
	return out
}

// plan lists the requests that bring a domain back to its backup, and what stays as it is.
func plan(now, old backup) (steps []step, notes []string) {
	path := url.PathEscape(old.Domain)
	var extra []string
	for _, g := range groups {
		saved := pick(old.Settings[g.name], writable[g.name])
		var known []string // Only compare what the file has.
		for f := range saved {
			known = append(known, f)
		}
		list := compare(g.name, pick(now.Settings[g.name], known), saved)
		if len(list) > 0 {
			var fields []string
			for _, d := range list {
				fields = append(fields, strings.Split(d.Setting, ".")[1])
			}
			// The API validates the default action together with its details.
			if slices.Contains(fields, "default_action") || slices.Contains(fields, "default_action_details") {
				fields = append(fields, "default_action", "default_action_details")
			}
			steps = append(steps, step{g.title + " settings", settingRows(g.title, list),
				change{http.MethodPatch, fmt.Sprintf(g.path, path), body(pick(saved, fields))}})
		}
		if g.name != "waf" || old.Settings["waf"]["packages"] == nil {
			continue
		}
		installed, wanted := packages(now.Settings["waf"]), packages(old.Settings["waf"])
		for _, id := range sorted(wanted) {
			fields := pick(wanted[id], packageFields)
			base := "/waf/" + path + "/packages"
			current, ok := installed[id]
			if !ok {
				fields["id"] = wanted[id]["id"]
				steps = append(steps, step{"WAF package " + clean(id), [][]string{{g.title, clean(id) + " package", "not installed", "installed"}},
					change{http.MethodPost, base, body(fields)}})
			} else if list := compare("waf.packages."+id, pick(current, packageFields), fields); len(list) > 0 {
				steps = append(steps, step{"WAF package " + clean(id), settingRows(g.title, list),
					change{http.MethodPatch, base + "/" + url.PathEscape(id), body(fields)}})
			}
		}
		for _, id := range sorted(installed) {
			if wanted[id] == nil {
				extra = append(extra, "WAF package "+clean(id))
			}
		}
	}

	var managed []string
	matches := match(now.Records, old.Records)
	for i, r := range old.Records {
		base := "/dns/" + path + "/records"
		fields := pick(r, recordFields)
		var current map[string]any
		if matches[i] >= 0 {
			current = now.Records[matches[i]]
		}
		have := pick(current, recordFields)
		name := recordName(r)
		switch {
		case current != nil && reflect.DeepEqual(have, fields):
		case r["is_protected"] == true || current["is_protected"] == true:
			managed = append(managed, name)
		case current == nil:
			steps = append(steps, step{name, [][]string{{"DNS", name, "missing", recordTarget(r)}}, change{http.MethodPost, base, body(fields)}})
		default:
			s := step{name: name, change: change{http.MethodPut, base + "/" + url.PathEscape(fmt.Sprint(current["id"])), body(fields)}}
			for _, f := range recordFields {
				if reflect.DeepEqual(have[f], fields[f]) {
					continue
				}
				a, b := clean(body(have[f])), clean(body(fields[f]))
				if f == "value" && recordTarget(current) != recordTarget(r) {
					a, b = recordTarget(current), recordTarget(r)
				}
				s.rows = append(s.rows, []string{"DNS", name + ": " + strings.ReplaceAll(f, "_", " "), a, b})
			}
			steps = append(steps, s)
		}
	}
	for i, r := range now.Records {
		if !slices.Contains(matches, i) && r["is_protected"] != true {
			extra = append(extra, recordName(r))
		}
	}
	if len(extra) > 0 {
		notes = append(notes, "Not in the backup, stays as it is: "+strings.Join(extra, ", "))
	}
	if len(managed) > 0 {
		notes = append(notes, "Managed by VergeCloud, not restored: "+strings.Join(managed, ", "))
	}
	return steps, notes
}

func sorted(m map[string]map[string]any) []string {
	var keys []string
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// match finds the current record of every record in a backup, or -1. A record
// that was deleted and created again has another ID.
func match(now, old []map[string]any) []int {
	matches := slices.Repeat([]int{-1}, len(old))
	same := func(a, b map[string]any, fields ...string) bool {
		return reflect.DeepEqual(pick(a, fields), pick(b, fields))
	}
	// An address that moved is a change of the record, not a second record that shares its traffic.
	moved := func(a, b map[string]any) bool {
		single := func(list []map[string]any) bool {
			first := slices.IndexFunc(list, func(r map[string]any) bool { return same(r, b, "type", "name") })
			return first >= 0 && !slices.ContainsFunc(list[first+1:], func(r map[string]any) bool { return same(r, b, "type", "name") })
		}
		return same(a, b, "type", "name") && slices.Contains([]any{"a", "aaaa", "cname", "aname"}, b["type"]) && single(now) && single(old)
	}
	for _, equal := range []func(a, b map[string]any) bool{
		func(a, b map[string]any) bool { return a["id"] != nil && a["id"] == b["id"] },
		func(a, b map[string]any) bool { return same(a, b, "type", "name", "value") },
		moved,
	} {
		for i, b := range old {
			for j, a := range now {
				if matches[i] < 0 && !slices.Contains(matches, j) && equal(a, b) {
					matches[i] = j
				}
			}
		}
	}
	return matches
}

func recordName(r map[string]any) string {
	return clean(strings.ToUpper(fmt.Sprint(r["type"])) + " " + fmt.Sprint(r["name"]))
}

func recordTarget(r map[string]any) string {
	var out record
	_ = json.Unmarshal([]byte(body(r)), &out)
	return out.target()
}

// ExportCommand saves the settings and DNS records of a domain.
func ExportCommand(authorize func(*http.Request) error) *cobra.Command {
	return &cobra.Command{
		Use:   "export <domain>",
		Short: "Save the settings and DNS records of a domain as JSON",
		Long: "Write the SSL, WAF, firewall and caching settings and all DNS records of a domain to the output, always as JSON.\n" +
			"It is read-only. It leaves out certificates, private keys, firewall and WAF rules, page rules and load balancers.",
		Example:           "vergecloud cdn export example.com > example.com.json",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeDomains(authorize, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			b, err := export(cmd.Context(), newClient(authorize), args[0])
			if err != nil {
				return err // Never write half a backup.
			}
			return writeJSON(cmd.OutOrStdout(), b)
		},
	}
}

// RestoreCommand brings a domain back to a file of ExportCommand.
func RestoreCommand(authorize func(*http.Request) error) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "restore <file>",
		Short: "Bring a domain back to a file of cdn export",
		Long: "Compare a domain with a file of cdn export, show the changes and apply them after a confirmation.\n" +
			"Records and WAF packages that are not in the file stay as they are. Without a terminal it only shows the changes, unless --yes is set.",
		Example: "vergecloud cdn restore example.com.json",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			if format, _ := cmd.Flags().GetString("output"); format != "table" {
				return errors.New("restore only has table output")
			}
			old, err := readBackup(args[0])
			if err != nil {
				return err
			}
			ctx, out, api := cmd.Context(), cmd.OutOrStdout(), newClient(authorize)
			now, err := export(ctx, api, old.Domain)
			if err != nil {
				return err
			}
			steps, notes := plan(now, old)

			name := clean(old.Domain)
			title := gradient("◉ VergeCloud") + rail.Render("  ›  ") + bold.Render(name) +
				dim.Render("  restore to "+old.Exported.Local().Format("2006-01-02 15:04"))
			headers := []string{"Area", "Setting", "Now", "Backup"}
			var rows [][]string
			for _, s := range steps {
				rows = append(rows, s.rows...)
			}
			width, _, sizeErr := term.GetSize(int(os.Stdout.Fd()))
			_, _ = lipgloss.Fprintln(out, title)
			if len(rows) > 0 && out == os.Stdout && sizeErr == nil {
				area := ""
				for _, row := range rows {
					if row[0] == area {
						row[0] = ""
					} else {
						area = row[0]
					}
					row[2], row[3] = paint(row[2]), paint(row[3])
				}
				_, _ = lipgloss.Fprintln(out, grid(headers, rows, width))
			} else if len(rows) > 0 {
				_ = columns(out, headers, rows)
			}
			for _, note := range notes {
				_, _ = lipgloss.Fprintln(out, dim.Render(note))
			}
			if len(steps) == 0 {
				_, err = lipgloss.Fprintln(out, good.Bold(true).Render("✓ Nothing to restore"))
				return err
			}

			if !yes {
				if cmd.InOrStdin() != os.Stdin || !term.IsTerminal(int(os.Stdin.Fd())) {
					return errors.New("nothing was changed; add --yes to apply the changes")
				}
				_, _ = lipgloss.Fprint(cmd.ErrOrStderr(), warn.Bold(true).Render("! Apply these changes to "+name+" now?")+dim.Render(" [y/N] "))
				line := make(chan string, 1)
				go func() {
					answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
					line <- answer
				}()
				var answer string
				select {
				case <-ctx.Done(): // Ctrl+C does not end the read.
				case answer = <-line:
				}
				if answer = strings.ToLower(strings.TrimSpace(answer)); answer != "y" && answer != "yes" {
					return errors.New("cancelled, nothing was changed")
				}
			}
			done := 0
			for _, s := range steps {
				if ctx.Err() != nil {
					break
				}
				if err := api.do(ctx, s.method, s.path, s.body, nil); err != nil {
					_, _ = lipgloss.Fprintln(out, bad.Bold(true).Render("✗ "+s.name)+"  "+clean(err.Error()))
					continue
				}
				done++
				_, _ = lipgloss.Fprintln(out, good.Render("✓ "+s.name))
			}
			if done < len(steps) {
				return fmt.Errorf("%d of %d changes were applied; run the command again to see the rest", done, len(steps))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Do not ask for confirmation")
	return cmd
}
