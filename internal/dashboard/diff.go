package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// ErrDifferent sets the exit code after a list of differences.
var ErrDifferent = errors.New("the settings differ")

// ponytail: settings only. DNS records and page rules need matching without IDs and hostnames.
var groups = []struct{ name, path string }{
	{"ssl", "/ssl/%s"},
	{"waf", "/waf/%s/settings"},
	{"firewall", "/firewall/%s/settings"},
	{"caching", "/caching/%s"},
}

// notSettings are fields that belong to one domain or describe a WAF package.
var notSettings = []string{"certificates", "orders", "id", "name", "id", "name", "provider", "params_schema"}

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
		if len(list) > 0 || len(v) == 0 {
			slices.Sort(list) // The API lists are sets.
			out[clean(path)] = clean("[" + strings.Join(list, ", ") + "]")
		}
		return
	case string:
		if v != "" {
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
		a, b := map[string]string{}, map[string]string{}
		flatten(a, g.name, data[2*i])
		flatten(b, g.name, data[2*i+1])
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
		for _, key := range keys {
			if a[key] != b[key] {
				list = append(list, difference{key, [2]string{a[key], b[key]}})
			}
		}
	}
	return list, nil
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
			switch {
			case format == "json":
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				enc.SetEscapeHTML(false)
				err = enc.Encode(map[string]any{"data": map[string]any{"domains": args, "differences": list}})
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
