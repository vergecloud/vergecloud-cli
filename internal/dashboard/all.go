package dashboard

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"golang.org/x/term"
)

// health is the checkup of one domain in the list of all domains.
type health struct {
	Domain   string  `json:"domain"`
	State    string  `json:"state"`  // Of the domain, such as active or pending.
	Status   string  `json:"status"` // The worst status of the checks.
	Error    string  `json:"error,omitempty"`
	Problems []check `json:"problems"` // Failures without a cause of their own come first.

	failures int
}

func newHealth(d domain, checks []check, err error) health {
	h := health{Domain: string(d.Name), State: string(d.Status), Status: passed, Problems: []check{}}
	if err != nil {
		h.Status, h.Error, h.failures = failed, clean(err.Error()), 1
		return h
	}
	for _, status := range []string{failed, caution} {
		for _, k := range checks {
			if k.Status == status && k.Cause == "" {
				h.Problems = append(h.Problems, k)
				if status == failed {
					h.failures++
				}
			}
		}
	}
	if len(h.Problems) > 0 {
		h.Status = h.Problems[0].Status
	}
	return h
}

// result tells what is wrong: the details of failures, or the names of warnings.
func (h health) result() string {
	if h.Error != "" {
		return "could not be checked: " + h.Error
	}
	var list []string
	for _, k := range h.Problems {
		if h.failures == 0 {
			list = append(list, k.Name)
		} else if k.Status == failed {
			list = append(list, k.Name+": "+k.Detail)
		}
	}
	return few(list)
}

// checkAll checks every active domain and sorts the worst first. The others
// follow as skipped, since a site that is not set up cannot be healthy.
func checkAll(ctx context.Context, api *client, step func(done, total int)) ([]health, error) {
	domains, err := all[domain](ctx, api, "/domains")
	if err != nil {
		return nil, err
	}
	var active []domain
	list, rest := []health{}, []health{}
	for _, d := range domains {
		if d.Status == "active" {
			active = append(active, d)
		} else {
			rest = append(rest, health{Domain: string(d.Name), State: string(d.Status), Status: skipped, Problems: []check{}})
		}
	}
	step(0, len(active))
	queue := make(chan domain)
	var mu sync.Mutex
	var wg sync.WaitGroup
	// ponytail: 4 domains at a time, which is about 30 API requests. Make it a flag if accounts need another pace.
	for range 4 {
		wg.Go(func() {
			for d := range queue {
				c := newCheckup(string(d.Name), api)
				err := c.run(ctx)
				c.web.CloseIdleConnections()
				mu.Lock()
				list = append(list, newHealth(d, c.checks, err))
				step(len(list), len(active))
				mu.Unlock()
			}
		})
	}
	for _, d := range active {
		if ctx.Err() != nil {
			break
		}
		queue <- d
	}
	close(queue)
	wg.Wait()
	slices.SortFunc(list, func(a, b health) int {
		return cmp.Or(cmp.Compare(b.failures, a.failures), cmp.Compare(len(b.Problems), len(a.Problems)), cmp.Compare(a.Domain, b.Domain))
	})
	slices.SortFunc(rest, func(a, b health) int {
		return cmp.Or(cmp.Compare(a.State, b.State), cmp.Compare(a.Domain, b.Domain))
	})
	return append(list, rest...), ctx.Err()
}

// totals sums up the list on one line.
func totals(list []health) string {
	counts, states := map[string]int{}, map[string]int{}
	for _, h := range list {
		counts[h.Status]++
		if h.Status == skipped {
			states[h.State]++
		}
	}
	verdict := good.Bold(true).Render("No failures")
	if n := counts[failed]; n > 0 {
		verdict = bad.Bold(true).Render(fmt.Sprintf("%d with failures", n))
	}
	rest := fmt.Sprintf(" · %d with warnings · %d healthy", counts[caution], counts[passed])
	if counts[skipped] > 0 {
		var parts []string
		for state, n := range states {
			parts = append(parts, fmt.Sprintf("%d %s", n, strings.ReplaceAll(state, "_", " ")))
		}
		slices.Sort(parts)
		rest += fmt.Sprintf(" · %d not checked (%s)", counts[skipped], strings.Join(parts, ", "))
	}
	return verdict + dim.Render(rest)
}

// grid draws a table for a terminal.
func grid(headers []string, rows [][]string, width int) string {
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(rail).Headers(headers...).Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle()
			if row == table.HeaderRow {
				s = brand
			} else if col == 0 {
				s = bold
			}
			return s.Padding(0, 1)
		})
	out := t.String()
	if lipgloss.Width(out) > width {
		out = t.Width(width).String()
	}
	return out
}

// columns writes a table for pipes and logs.
func columns(w io.Writer, headers []string, rows [][]string) error {
	t := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(t, strings.ToUpper(strings.Join(headers, "\t")))
	for _, row := range rows {
		_, _ = fmt.Fprintln(t, strings.Join(row, "\t"))
	}
	return t.Flush()
}

// checkupAll is the command checkup --all.
func checkupAll(ctx context.Context, out io.Writer, api *client, format string, verbose bool) error {
	step := func(int, int) {}
	if term.IsTerminal(int(os.Stderr.Fd())) {
		step = func(done, total int) { fmt.Fprintf(os.Stderr, "\r%d of %d domains checked", done, total) }
		defer fmt.Fprint(os.Stderr, "\r\x1b[K") // Again after an error.
	}
	list, err := checkAll(ctx, api, step)
	if err != nil {
		return err
	}
	if term.IsTerminal(int(os.Stderr.Fd())) {
		fmt.Fprint(os.Stderr, "\r\x1b[K")
	}

	width, _, sizeErr := term.GetSize(int(os.Stdout.Fd()))
	terminal := out == os.Stdout && sizeErr == nil
	headers := []string{"Domain", "Status", "Result"}
	var rows [][]string
	for _, h := range list {
		switch {
		case h.Status == skipped && verbose:
			rows = append(rows, []string{h.Domain, h.Status, strings.ReplaceAll(h.State, "_", " ")})
		case h.Status != skipped:
			rows = append(rows, []string{h.Domain, h.Status, h.result()})
		}
	}
	switch {
	case format == "json":
		err = writeJSON(out, map[string]any{"data": list})
	case terminal:
		for _, row := range rows {
			row[1] = paint(mark(row[1], 0))
		}
		text := gradient("◉ VergeCloud") + rail.Render("  ›  ") + bold.Render("All domains") + dim.Render("  checkup") + "\n"
		if len(rows) > 0 {
			text += grid(headers, rows, width) + "\n"
		}
		text += totals(list) + "\n" + dim.Render("Details and fixes: ") + brand.Render("vergecloud cdn checkup <domain>")
		_, err = lipgloss.Fprintln(out, text)
	default:
		if err = columns(out, headers, rows); err == nil {
			_, err = lipgloss.Fprintln(out, "\n"+totals(list))
		}
	}
	if err == nil && slices.ContainsFunc(list, func(h health) bool { return h.Status == failed }) {
		return ErrUnhealthy
	}
	return err
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
