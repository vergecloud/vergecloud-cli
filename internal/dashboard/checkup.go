package dashboard

import (
	"cmp"
	"context"
	cryptotls "crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// ErrUnhealthy sets the exit code after a report with failures. The report has
// already said what is wrong, so it needs no message of its own.
var ErrUnhealthy = errors.New("the checkup found problems")

const (
	passed  = "pass"
	caution = "warning"
	failed  = "fail"
	skipped = "skipped"
)

// check is one row of the report. An empty status means it is still running.
type check struct {
	ID      string `json:"id"`
	Area    string `json:"area"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Detail  string `json:"detail"`
	Fix     string `json:"fix,omitempty"`
	Command string `json:"command,omitempty"`
	Cause   string `json:"cause,omitempty"` // ID of the failed check behind this failure.

	change  change // Does the same as Command. Empty when the fix is not a single safe request.
	problem string // Why the change could not be applied.
}

// smartItem starts the ID of every item of the Smart Checker report.
const smartItem = "smart-checker:"

type change struct{ method, path, body string }

type checkup struct {
	api    *client
	web    *http.Client
	domain string

	mu     sync.Mutex
	checks []check
	extra  []check // Single records and hosts, summed up in checks.
}

func newCheckup(name string, api *client) *checkup {
	return &checkup{
		api:    api,
		domain: strings.ToLower(strings.TrimSuffix(name, ".")),
		web: &http.Client{
			Timeout:       10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		checks: []check{
			{ID: "status", Area: "Domain", Name: "Status"},
			{ID: "nameservers", Area: "Domain", Name: "Nameservers"},
			{ID: "records", Area: "DNS", Name: "Records"},
			{ID: "website", Area: "Edge", Name: "Website"},
			{ID: "certificate", Area: "Edge", Name: "Certificate"},
			{ID: "redirect", Area: "Edge", Name: "HTTP to HTTPS"},
			{ID: "hosts", Area: "Edge", Name: "Other hosts"},
			{ID: "origin", Area: "Origin", Name: "Connection"},
			{ID: "tls", Area: "Settings", Name: "SSL/TLS"},
			{ID: "firewall", Area: "Settings", Name: "Firewall"},
			{ID: "waf", Area: "Settings", Name: "WAF"},
			{ID: "caching", Area: "Settings", Name: "Caching"},
			{ID: "smart-checker", Area: "Settings", Name: "Smart Checker"},
		},
	}
}

func (c *checkup) find(id string) *check {
	return &c.checks[slices.IndexFunc(c.checks, func(k check) bool { return k.ID == id })]
}

// set finishes a check. Fix is advice and an optional command.
func (c *checkup) set(id, status, detail string, fix ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := c.find(id)
	k.Status, k.Detail = status, clean(detail) // Servers and resolvers choose parts of the detail.
	if len(fix) > 0 {
		k.Fix = clean(fix[0])
	}
	if len(fix) > 1 {
		k.Command = "vergecloud cdn " + fix[1]
	}
}

// offer lets the dashboard apply the fix of a check.
func (c *checkup) offer(id, method, path, body string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.find(id).change = change{method, path, body}
}

// apply sends the change of a check and keeps the error for the screen.
func (c *checkup) apply(ctx context.Context, k check) bool {
	err := c.api.do(ctx, k.change.method, k.change.path, k.change.body, nil)
	if err != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.find(k.ID).problem = clean(err.Error())
	} else if strings.HasPrefix(k.ID, smartItem) {
		// The report is a snapshot, so the item stays troubled until there is a new one.
		_ = c.api.do(ctx, http.MethodPost, "/smart-checker/"+url.PathEscape(c.domain), "", nil)
	}
	return err == nil
}

func (c *checkup) add(k check) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k.Detail = clean(k.Detail)
	c.extra = append(c.extra, k)
}

func (c *checkup) host(r record) string {
	if r.Name == "@" || r.Name == "" {
		return c.domain
	}
	return string(r.Name) + "." + c.domain
}

func (r record) web() bool {
	return slices.Contains([]string{"a", "aaaa", "cname", "aname"}, strings.ToLower(string(r.Type)))
}

func (c *checkup) run(ctx context.Context) error {
	path := url.PathEscape(c.domain)
	var d struct {
		domain
		NS          []text          `json:"ns_keys"`
		Restriction json.RawMessage `json:"restriction"`
	}
	if err := c.api.get(ctx, "/domains/"+path, &d); err != nil {
		return err
	}
	restriction := strings.Trim(string(d.Restriction), `[]" `)
	switch {
	case restriction != "" && restriction != "null":
		c.set("status", failed, "restricted: "+restriction, "Contact VergeCloud support to lift the restriction.")
	case d.Status == "active":
		c.set("status", passed, fmt.Sprintf("active, %s setup, %s plan", d.Type, d.Plan.Name))
	case d.Type == "partial":
		c.set("status", failed, string(d.Status), "Finish the CNAME setup, then ask VergeCloud to check it again.",
			"domains cname-setup check "+c.domain)
		c.offer("status", http.MethodGet, "/domains/"+path+"/cname-setup/check", "")
	default:
		c.set("status", failed, string(d.Status), "Finish the domain setup, then ask VergeCloud to check it again.",
			"domains nameservers check "+c.domain)
		c.offer("status", http.MethodGet, "/domains/"+path+"/ns-keys/check", "")
	}

	var wg sync.WaitGroup
	wg.Go(func() { c.nameservers(ctx, string(d.Type), d.NS) })
	wg.Go(func() { c.settings(ctx, path) })
	var origin string // Failure of the origin, reported once the website's state is known.
	var code int
	wg.Go(func() {
		data, err := c.api.records(ctx, path)
		records, _ := data.([]record)
		if err != nil {
			c.set("records", caution, "could not read the records: "+err.Error())
			c.set("hosts", skipped, "needs the DNS records")
		}
		// The website is the root of the domain, or www when the root has no record.
		site := c.domain
		if !slices.ContainsFunc(records, func(r record) bool { return r.web() && c.host(r) == site }) &&
			slices.ContainsFunc(records, func(r record) bool { return r.web() && r.Name == "www" }) {
			site = "www." + c.domain
		}
		var inner sync.WaitGroup
		if err == nil {
			inner.Go(func() { c.records(ctx, records) })
			inner.Go(func() { c.hosts(ctx, records, site) })
		}
		inner.Go(func() { code = c.website(ctx, site) })
		inner.Go(func() { c.redirect(ctx, site) })
		inner.Go(func() { origin = c.origin(ctx, records, site) })
		inner.Wait()
	})
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if origin != "" {
		if code >= 500 {
			c.set("origin", failed, origin, "Start the web server on the origin and let the VergeCloud edge through its firewall. "+
				"If the origin moved, update the DNS record.", "dns dns-records list "+c.domain)
		} else {
			// Origins should only accept the edge, so this is expected on a site that works.
			c.set("origin", skipped, origin+" from here; it may only accept the edge")
		}
	}
	c.blame("nameservers", "records", "website", "certificate", "redirect")
	c.blame("certificate", "website")
	if code >= 500 {
		c.blame("origin", "website")
	}
	return nil
}

// blame marks failures as the result of another one, so that one problem is
// reported once and only its cause gets a fix.
func (c *checkup) blame(cause string, ids ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.find(cause).Status != failed {
		return
	}
	for _, id := range ids {
		if k := c.find(id); k.Status == failed && k.Cause == "" {
			k.Cause, k.Fix, k.Command, k.change = cause, "", "", change{}
		}
	}
}

func (c *checkup) nameservers(ctx context.Context, kind string, want []text) {
	if kind == "partial" {
		c.set("nameservers", skipped, "not used by a CNAME setup")
		return
	}
	var names, got []string
	for _, ns := range want {
		names = append(names, strings.ToLower(strings.TrimSuffix(string(ns), ".")))
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	list, err := net.DefaultResolver.LookupNS(ctx, c.domain+".")
	for _, ns := range list {
		got = append(got, strings.ToLower(strings.TrimSuffix(ns.Host, ".")))
	}
	slices.Sort(names)
	slices.Sort(got)
	fix := "At your domain registrar, set the nameservers to " + strings.Join(names, " and ") + "."
	switch {
	case len(got) == 0:
		c.set("nameservers", failed, reason(err), fix)
	case !slices.Equal(names, got):
		c.set("nameservers", failed, "delegated to "+strings.Join(got, ", "), fix)
	default:
		c.set("nameservers", passed, strings.Join(got, ", "))
	}
}

// each runs f for every item, a few at a time.
func each[T any](items []T, f func(T)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, 16)
	for _, item := range items {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			f(item)
		})
	}
	wg.Wait()
}

func (c *checkup) records(ctx context.Context, records []record) {
	var mu sync.Mutex
	var total int
	var broken []string
	each(records, func(r record) {
		detail, ok, known := c.resolve(ctx, r)
		if !known {
			return
		}
		k := check{ID: "record:" + strings.ToLower(string(r.Type)) + ":" + string(r.Name), Area: "DNS",
			Name: strings.ToUpper(string(r.Type)) + " " + string(r.Name), Status: passed, Detail: detail}
		mu.Lock()
		total++
		if !ok {
			k.Status = caution
			broken = append(broken, k.Name)
		}
		mu.Unlock()
		c.add(k)
	})
	slices.Sort(broken)
	switch {
	case total == 0:
		c.set("records", caution, "no records to check", "Add a DNS record for the website.", "dns dns-records create --help")
	case len(broken) == 0:
		c.set("records", passed, fmt.Sprintf("%d of %d answer as configured", total, total))
	default:
		status := caution
		if len(broken) == total {
			status = failed
		}
		c.set("records", status, fmt.Sprintf("%d of %d answer as configured; wrong: %s", total-len(broken), total, few(broken)),
			"Compare the records with their answers. A recent change needs one TTL to spread.", "checkup "+c.domain+" --verbose")
	}
}

// resolve compares public DNS with a record. Known is false for types that are not checked.
func (c *checkup) resolve(ctx context.Context, r record) (detail string, ok, known bool) {
	if strings.Contains(string(r.Name), "*") {
		return "", false, false
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	name, kind := c.host(r)+".", strings.ToLower(string(r.Type))
	var want, got []string
	var err error
	subset := false // Load balancing and geo rules return some of the addresses.
	host := func(s string) string { return strings.ToLower(strings.TrimSuffix(s, ".")) }
	switch {
	case kind == "cname" && !r.Cloud.on():
		// The resolver only tells where a chain ends, so the record and its target must end at the same name.
		var end string
		if end, err = net.DefaultResolver.LookupCNAME(ctx, name); err == nil {
			got = []string{host(end)}
		}
		want = []string{host(string(r.values()[0].Host))}
		if end, err := net.DefaultResolver.LookupCNAME(ctx, want[0]+"."); err == nil {
			want = []string{host(end)}
		}
	case r.web():
		network := "ip"
		if !r.Cloud.on() && kind != "aname" { // Proxied names answer with edge addresses.
			network = map[string]string{"a": "ip4", "aaaa": "ip6"}[kind]
			subset = true
			for _, v := range r.values() {
				want = append(want, net.ParseIP(string(v.IP)).String())
			}
		}
		var ips []net.IP
		ips, err = net.DefaultResolver.LookupIP(ctx, network, name)
		for _, ip := range ips {
			got = append(got, ip.String())
		}
	case kind == "mx":
		v := r.values()[0]
		var list []*net.MX
		list, err = net.DefaultResolver.LookupMX(ctx, name)
		for _, mx := range list {
			answer := host(mx.Host)
			if v.Priority != "" {
				answer = fmt.Sprintf("%d %s", mx.Pref, answer)
			}
			got = append(got, answer)
		}
		want = []string{strings.TrimSpace(string(v.Priority) + " " + host(string(v.Host)))}
	case kind == "txt":
		got, err = net.DefaultResolver.LookupTXT(ctx, name)
		for i := range got {
			got[i] = clean(got[i]) // As the configured text.
		}
		want = []string{string(r.values()[0].Text)}
	default:
		return "", false, false
	}
	if len(got) == 0 {
		return reason(err), false, true
	}
	answer := strings.Join(got, ", ")
	outer, part := got, want
	if subset {
		outer, part = want, got
	}
	for _, v := range part {
		if !slices.Contains(outer, v) {
			return "answers " + answer + "; expected " + strings.Join(want, ", "), false, true
		}
	}
	return answer, true, true
}

func (c *checkup) fetch(ctx context.Context, address string) (*http.Response, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "vergecloud-cli")
	start := time.Now()
	resp, err := c.web.Do(req)
	if err != nil {
		return nil, 0, err
	}
	_ = resp.Body.Close()
	return resp, time.Since(start), nil
}

// website checks the page and the certificate with one request, and returns the HTTP status.
func (c *checkup) website(ctx context.Context, site string) int {
	resp, took, err := c.fetch(ctx, "https://"+site+"/")
	if invalid := (*cryptotls.CertificateVerificationError)(nil); errors.As(err, &invalid) {
		c.set("certificate", failed, reason(err), "Look at the certificates of the domain and issue or upload one that covers "+site+".",
			"ssl get "+c.domain)
		c.set("website", failed, "browsers refuse the certificate", "Fix the certificate first.")
		return 0
	}
	if err != nil {
		c.set("certificate", skipped, "no HTTPS connection")
		c.set("website", failed, reason(err), "Check that "+site+" has a DNS record and that SSL is on.", "ssl get "+c.domain)
		return 0
	}
	leaf := resp.TLS.PeerCertificates[0]
	days := int(time.Until(leaf.NotAfter).Hours() / 24)
	issuer := leaf.Issuer.CommonName
	if len(leaf.Issuer.Organization) > 0 {
		issuer = leaf.Issuer.Organization[0]
	}
	detail := fmt.Sprintf("%s, %d days left, %s", issuer, days, cryptotls.VersionName(resp.TLS.Version))
	if days < 14 {
		c.set("certificate", caution, detail, "The certificate should have been renewed by now. Look at its state.", "ssl get "+c.domain)
	} else {
		c.set("certificate", passed, detail)
	}

	detail = fmt.Sprintf("HTTP %d in %s", resp.StatusCode, took.Round(10*time.Millisecond))
	switch {
	case resp.StatusCode >= 500:
		fix := "The edge answers but the page fails. Look at the web server log of the origin."
		if id := resp.Header.Get("X-Request-Id"); id != "" {
			fix += " Request ID for support: " + id
		}
		c.set("website", failed, detail, fix)
	case resp.StatusCode >= 400:
		c.set("website", caution, detail, "The site refuses visitors without a login. Check the page and the firewall rules if that is not intended.",
			"firewall rules --help")
	default:
		c.set("website", passed, detail)
	}
	return resp.StatusCode
}

func (c *checkup) redirect(ctx context.Context, site string) {
	resp, _, err := c.fetch(ctx, "http://"+site+"/")
	if err != nil {
		c.set("redirect", failed, reason(err), "Port 80 should answer. Check the DNS record of "+site+".", "dns dns-records list "+c.domain)
		return
	}
	if to := resp.Header.Get("Location"); resp.StatusCode/100 == 3 && strings.HasPrefix(to, "https://") {
		c.set("redirect", passed, fmt.Sprintf("HTTP %d to %s", resp.StatusCode, to))
		return
	}
	c.set("redirect", caution, fmt.Sprintf("HTTP %d without a redirect", resp.StatusCode),
		"Send visitors to HTTPS.", "ssl update "+c.domain+` --data '{"https_redirect":true}'`)
	c.offer("redirect", http.MethodPatch, "/ssl/"+url.PathEscape(c.domain), `{"https_redirect":true}`)
}

// hosts requests the other proxied names.
func (c *checkup) hosts(ctx context.Context, records []record, site string) {
	var names []string
	for _, r := range records {
		if h := c.host(r); r.web() && r.Cloud.on() && h != site && !strings.Contains(h, "*") {
			names = append(names, h)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	if len(names) == 0 {
		c.set("hosts", skipped, "no other proxied hosts")
		return
	}
	var mu sync.Mutex
	var broken []string
	each(names, func(h string) {
		k := check{ID: "host:" + h, Area: "Edge", Name: h, Status: passed}
		resp, took, err := c.fetch(ctx, "https://"+h+"/")
		if err != nil {
			k.Status, k.Detail = caution, reason(err)
		} else {
			k.Detail = fmt.Sprintf("HTTP %d in %s", resp.StatusCode, took.Round(10*time.Millisecond))
			if resp.StatusCode >= 500 {
				k.Status = caution
			}
		}
		if k.Status != passed {
			mu.Lock()
			broken = append(broken, strings.TrimSuffix(h, "."+c.domain))
			mu.Unlock()
		}
		c.add(k)
	})
	slices.Sort(broken)
	if len(broken) == 0 {
		c.set("hosts", passed, fmt.Sprintf("%d of %d work", len(names), len(names)))
		return
	}
	c.set("hosts", caution, fmt.Sprintf("%d of %d work; failing: %s", len(names)-len(broken), len(names), few(broken)),
		"See the error of each host.", "checkup "+c.domain+" --verbose")
}

// origin connects to the servers behind the website and returns what failed.
func (c *checkup) origin(ctx context.Context, records []record, site string) string {
	var ok, down []string
	skippedIPv6 := false
	dialer := net.Dialer{Timeout: 5 * time.Second}
	// Connecting UDP sends nothing; it only fails when there is no IPv6 route.
	probe, noIPv6 := dialer.DialContext(ctx, "udp6", "[2001:db8::1]:53")
	if noIPv6 == nil {
		_ = probe.Close()
	}
	type server struct {
		host  string
		ports []string
	}
	var servers []server
	for _, r := range records {
		if !r.web() || !r.Cloud.on() || c.host(r) != site {
			continue
		}
		for _, v := range r.values() {
			s := server{host: strings.TrimSuffix(cmp.Or(string(v.IP), string(v.Host), string(v.Location)), ".")}
			switch {
			case s.host == "":
				continue
			case noIPv6 != nil && strings.Contains(s.host, ":"):
				skippedIPv6 = true
				continue
			case v.Port != "" && v.Port != "0" && v.Port != "-1":
				s.ports = []string{string(v.Port)}
			case r.Upstream == "http":
				s.ports = []string{"80"}
			case r.Upstream == "https":
				s.ports = []string{"443"}
			default:
				s.ports = []string{"443", "80"}
			}
			servers = append(servers, s)
		}
	}
	var mu sync.Mutex
	each(servers, func(s server) {
		var problem string
		for _, port := range s.ports {
			address := net.JoinHostPort(s.host, port)
			conn, err := dialer.DialContext(ctx, "tcp", address)
			if err == nil {
				_ = conn.Close()
				mu.Lock()
				ok = append(ok, address)
				mu.Unlock()
				return
			}
			problem = address + " " + reason(err)
		}
		mu.Lock()
		down = append(down, problem)
		mu.Unlock()
	})
	slices.Sort(ok)
	slices.Sort(down)
	switch {
	case len(down) > 0:
		return few(down)
	case len(ok) > 0:
		c.set("origin", passed, few(ok)+" accepts connections")
	case skippedIPv6:
		c.set("origin", skipped, "only has IPv6 addresses, and this network has no IPv6")
	default:
		c.set("origin", skipped, "no proxied record for "+site)
	}
	return ""
}

func (c *checkup) settings(ctx context.Context, path string) {
	var wg sync.WaitGroup
	defer wg.Wait()
	unread := func(id string, err error) { c.set(id, caution, "could not read the setting: "+err.Error()) }
	wg.Go(func() {
		var s tls
		if err := c.api.get(ctx, "/ssl/"+path, &s); err != nil {
			unread("tls", err)
			return
		}
		state := map[bool]string{true: "on", false: "off"}
		detail := fmt.Sprintf("on, minimum %s, HSTS %s, HTTP/3 %s", cmp.Or(string(s.Version), "TLS default"), state[s.HSTS.on()], state[s.QUIC.on()])
		switch {
		case !s.Status.on():
			c.set("tls", caution, "off", "Turn on SSL.", "ssl update "+c.domain+` --data '{"ssl_status":true}'`)
			c.offer("tls", http.MethodPatch, "/ssl/"+path, `{"ssl_status":true}`)
		case s.Version == "TLSv1" || s.Version == "TLSv1.1":
			c.set("tls", caution, detail, "Refuse outdated TLS versions.", "ssl update "+c.domain+` --data '{"tls_version":"TLSv1.2"}'`)
			c.offer("tls", http.MethodPatch, "/ssl/"+path, `{"tls_version":"TLSv1.2"}`)
		default:
			c.set("tls", passed, detail)
		}
	})
	wg.Go(func() {
		var s security
		if err := c.api.get(ctx, "/firewall/"+path+"/settings", &s.Firewall); err != nil {
			unread("firewall", err)
		} else if s.Firewall.Enabled.on() {
			c.set("firewall", passed, "on, default "+string(s.Firewall.Default))
		} else {
			c.set("firewall", caution, "off", "Review the firewall settings.", "firewall settings get "+c.domain)
		}
	})
	wg.Go(func() {
		var s security
		detect := "waf settings update " + c.domain + ` --data '{"mode":"detect"}'`
		if err := c.api.get(ctx, "/waf/"+path+"/settings", &s.WAF); err != nil {
			unread("waf", err)
		} else if s.WAF.Enabled.on() && s.WAF.Mode != "off" {
			c.set("waf", passed, string(s.WAF.Mode)+" mode")
		} else {
			c.set("waf", caution, "off", "Start in detect mode, which logs attacks and blocks nothing.", detect)
			c.offer("waf", http.MethodPatch, "/waf/"+path+"/settings", `{"mode":"detect"}`)
		}
	})
	wg.Go(func() {
		var s caching
		if err := c.api.get(ctx, "/caching/"+path, &s); err != nil {
			unread("caching", err)
			return
		}
		switch {
		case s.Development.on():
			c.set("caching", caution, "bypassed by developer mode", "Turn off developer mode when you are done.",
				"caching update "+c.domain+` --data '{"cache_developer_mode":false}'`)
			c.offer("caching", http.MethodPatch, "/caching/"+path, `{"cache_developer_mode":false}`)
		case s.Status == "off":
			c.set("caching", caution, "off, every request goes to the origin", "Cache each address with its query string.",
				"caching update "+c.domain+` --data '{"cache_status":"query_string"}'`)
			c.offer("caching", http.MethodPatch, "/caching/"+path, `{"cache_status":"query_string"}`)
		default:
			c.set("caching", passed, "on, edge lifetime "+string(s.MaxAge))
		}
	})
	wg.Go(func() {
		var s struct {
			Details []struct {
				ID     text `json:"id"`
				Status text `json:"status"`

				Details text `json:"details"`
			} `json:"details"`
			Created text `json:"created_at"`
		}
		report := func(status, detail, fix string) {
			c.set("smart-checker", status, detail, fix, "smart-checker create "+c.domain)
			c.offer("smart-checker", http.MethodPost, "/smart-checker/"+path, "")
		}
		if err := c.api.get(ctx, "/smart-checker/"+path+"/latest", &s); err != nil || len(s.Details) == 0 {
			report(skipped, "no report", "Create a report.")
			return
		}
		if at, ok := parseTime(string(s.Created)); ok && time.Since(at) > 7*24*time.Hour {
			report(skipped, "last report is from "+at.Format(time.DateOnly), "Create a new report.")
			return
		}
		troubled := 0
		for _, d := range s.Details {
			if d.Status == "troubled" {
				troubled++
				c.trouble(ctx, path, string(d.ID), string(d.Details))
			}
		}
		if troubled > 0 {
			report(caution, fmt.Sprintf("%d of %d troubled", troubled, len(s.Details)), "Fix the items below, then create a new report.")
		} else {
			c.set("smart-checker", passed, fmt.Sprintf("%d of %d safe", len(s.Details), len(s.Details)))
		}
	})
}

// trouble adds a row for a troubled item of the Smart Checker report.
func (c *checkup) trouble(ctx context.Context, path, item, detail string) {
	row := func(id, name, detail string, fix ...string) {
		c.mu.Lock()
		c.checks = append(c.checks, check{ID: id, Area: "Smart Checker", Name: clean(name)})
		c.mu.Unlock()
		c.set(id, caution, detail, fix...)
	}
	id, name := smartItem+item, strings.ReplaceAll(item, "_", " ")
	switch item {
	case "https_redirection":
		row(id, name, detail, "Send visitors to HTTPS.", "ssl update "+c.domain+` --data '{"https_redirect":true}'`)
		c.offer(id, http.MethodPatch, "/ssl/"+path, `{"https_redirect":true}`)
	case "domain_active_status":
		row(id, name, detail, "See the Status check at the top. If it passes, create a new report.")
	case "cloud_icon":
		data, _ := c.api.records(ctx, path)
		records, _ := data.([]record)
		found := false
		for _, r := range records {
			if r.web() && !r.Cloud.on() && (r.Name == "@" || r.Name == "www") {
				found = true
				key := id + ":" + string(r.ID)
				row(key, "proxy "+strings.ToUpper(string(r.Type))+" "+string(r.Name), "the proxy is off for "+c.host(r)+", "+r.target(),
					"Turn on the proxy. Visitors then reach "+c.host(r)+" through the VergeCloud edge.",
					"dns dns-records cloud "+c.domain+" "+string(r.ID)+" --cloud true")
				c.offer(key, http.MethodPut, "/dns/"+path+"/records/"+url.PathEscape(string(r.ID))+"/cloud", `{"cloud":true}`)
			}
		}
		if !found { // Also troubled when one of the two has no record.
			row(id, name, detail, "Check that the root and www both have a proxied record.", "dns dns-records list "+c.domain)
		}
	case "root_dns_record", "www_dns_record", "mx_dns_record":
		row(id, name, detail, "Add the record if you need it. Only you know its value.", "dns dns-records create --help")
	case "origin_ssl_port":
		row(id, name, detail, "Open the HTTPS port on the origin for the VergeCloud edge.")
	case "domain_expiration_days":
		row(id, name, detail, "Renew the domain at your registrar.")
	default: // The rest is about certificates.
		row(id, name, detail, "Look at the certificates of the domain.", "ssl get "+c.domain)
	}
}

// reason shortens a network error to its last part.
func reason(err error) string {
	var dns *net.DNSError
	var timeout net.Error
	switch {
	case err == nil:
		return "no answer"
	case errors.As(err, &dns) && dns.IsNotFound:
		return "does not resolve"
	case errors.As(err, &timeout) && timeout.Timeout():
		return "timed out"
	}
	for next := err; next != nil; next = errors.Unwrap(next) {
		err = next
	}
	return err.Error()
}

func few(list []string) string {
	if len(list) > 3 {
		return strings.Join(list[:3], ", ") + fmt.Sprintf(" and %d more", len(list)-3)
	}
	return strings.Join(list, ", ")
}

// rows returns the checks to show. Single records and hosts follow the check that sums them up.
func (c *checkup) rows(verbose bool) []check {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !verbose {
		return slices.Clone(c.checks)
	}
	slices.SortStableFunc(c.extra, func(a, b check) int { return cmp.Compare(a.ID, b.ID) })
	var out []check
	for _, k := range c.checks {
		out = append(out, k)
		prefix := map[string]string{"records": "record:", "hosts": "host:"}[k.ID]
		for _, e := range c.extra {
			if prefix != "" && strings.HasPrefix(e.ID, prefix) {
				out = append(out, e)
			}
		}
	}
	return out
}

// detail is the result of a check with the check that caused it.
func (c *checkup) detail(k check) string {
	if k.Cause != "" {
		c.mu.Lock()
		defer c.mu.Unlock()
		by := c.find(k.Cause)
		return k.Detail + " (caused by " + by.Area + " " + strings.ToLower(by.Name) + ")"
	}
	return k.Detail
}

// mark is a status for the screen, coloured by paint. Frame animates a running check.
func mark(status string, frame int) string {
	switch status {
	case passed:
		return "✓ pass"
	case caution:
		return "! warning"
	case failed:
		return "✗ fail"
	case skipped:
		return "○ skipped"
	}
	return string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[frame%10]) + " checking"
}

// table draws the report.
func (c *checkup) table(rows []check, width, frame int) string {
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(rail).
		Headers("Area", "Check", "Status", "Result").
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle()
			switch {
			case row == table.HeaderRow:
				s = brand
			case col == 0:
				s = bold
			case col == 3 && rows[row].Status == skipped:
				s = dim
			}
			return s.Padding(0, 1)
		})
	area := ""
	for _, k := range rows {
		label := k.Area
		if label == area {
			label = ""
		}
		area = k.Area
		t.Row(label, k.Name, paint(mark(k.Status, frame)), c.detail(k))
	}
	out := t.String()
	if lipgloss.Width(out) > width {
		out = t.Width(width).String()
	}
	return gradient("◉ VergeCloud") + rail.Render("  ›  ") + bold.Render(c.domain) + dim.Render("  checkup") + "\n" + out
}

// report is everything below the table: a health bar, the totals and the fixes.
func (c *checkup) report(took time.Duration, width int) string {
	var b strings.Builder
	counts := map[string]int{}
	problems := 0
	for _, k := range c.checks {
		counts[k.Status]++
		if k.Status == failed && k.Cause == "" {
			problems++
		}
	}
	for _, part := range []struct {
		status string
		style  lipgloss.Style
	}{{passed, good}, {caution, warn}, {failed, bad}, {skipped, rail}} {
		b.WriteString(part.style.Render(strings.Repeat("━", 3*counts[part.status])))
	}
	verdict := good.Bold(true).Render("Healthy")
	if problems == 1 {
		verdict = bad.Bold(true).Render("1 problem")
	} else if problems > 1 {
		verdict = bad.Bold(true).Render(fmt.Sprintf("%d problems", problems))
	}
	fmt.Fprintf(&b, "\n%s%s\n", verdict, dim.Render(fmt.Sprintf(" · %d passed · %d warnings · %d failed · %d skipped · %.1fs",
		counts[passed], counts[caution], counts[failed], counts[skipped], took.Seconds())))

	n := 0
	for _, status := range []string{failed, caution, skipped} {
		for _, k := range c.checks {
			if k.Status != status || k.Fix == "" {
				continue
			}
			n++
			style := warn
			if status == failed {
				style = bad
			}
			fmt.Fprintf(&b, "\n%s %s\n", style.Bold(true).Render(fmt.Sprintf("%d. %s: %s", n, k.Area, k.Name)), dim.Render(k.Detail))
			b.WriteString(lipgloss.NewStyle().Width(width).PaddingLeft(3).Render(k.Fix) + "\n")
			if k.Command != "" { // Never wrapped, so it can be copied.
				b.WriteString("   " + brand.Render(k.Command) + "\n")
			}
		}
	}
	return b.String()
}

// plain is the report for pipes and logs.
func (c *checkup) plain(w io.Writer, rows []check) error {
	t := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(t, "AREA\tCHECK\tSTATUS\tRESULT")
	for _, k := range rows {
		_, _ = fmt.Fprintf(t, "%s\t%s\t%s\t%s\n", k.Area, k.Name, k.Status, c.detail(k))
	}
	return t.Flush()
}

type (
	frameMsg    struct{}
	finishedMsg struct{ err error }
)

// progress shows the table while the checks run.
type progress struct {
	*checkup
	ctx      context.Context
	cancel   context.CancelFunc
	width    int
	frame    int
	finished bool
	err      error
}

func nextFrame() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return frameMsg{} })
}

func (p *progress) Init() tea.Cmd {
	return tea.Batch(nextFrame(), func() tea.Msg { return finishedMsg{p.run(p.ctx)} })
}

func (p *progress) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case frameMsg:
		p.frame++
		return p, nextFrame()
	case finishedMsg:
		p.finished, p.err = true, msg.err
		return p, tea.Quit
	case tea.WindowSizeMsg:
		p.width = msg.Width
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			p.cancel()
			p.finished, p.err = true, errors.New("canceled")
			return p, tea.Quit
		}
	}
	return p, nil
}

func (p *progress) View() tea.View {
	if p.finished { // The final report is printed after the program, so it is never cut to the window.
		return tea.NewView("")
	}
	return tea.NewView(p.table(p.rows(false), p.width, p.frame))
}

// completeDomains completes the first arguments of a command with domain names.
func completeDomains(authorize func(*http.Request) error, count int) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, typed string) ([]string, cobra.ShellCompDirective) {
		var names []string
		if len(args) < count {
			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
			defer cancel()
			var list []domain
			_ = newClient(authorize).get(ctx, "/domains?per_page=100&search="+url.QueryEscape(typed), &list)
			for _, d := range list {
				names = append(names, string(d.Name))
			}
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

// CheckupCommand checks a domain from the outside and compares it with its settings.
func CheckupCommand(authorize func(*http.Request) error) *cobra.Command {
	var verbose, every bool
	cmd := &cobra.Command{
		Use:   "checkup <domain>",
		Short: "Check the health of a domain and suggest fixes",
		Long: "Check DNS, the website, its certificate, the origin and the settings of a domain, and suggest fixes.\n" +
			"With --all it checks every active domain and lists the worst first. It is read-only. The exit code is 1 when a check fails; warnings do not count.",
		Args: func(cmd *cobra.Command, args []string) error {
			if every {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		ValidArgsFunction: completeDomains(authorize, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			format, _ := cmd.Flags().GetString("output")
			if format != "table" && format != "json" {
				return fmt.Errorf("invalid --output %q: use table or json", format)
			}
			if every {
				return checkupAll(cmd.Context(), cmd.OutOrStdout(), newClient(authorize), format, verbose)
			}
			c := newCheckup(args[0], newClient(authorize))
			start := time.Now()
			out := cmd.OutOrStdout()
			width, _, err := term.GetSize(int(os.Stdout.Fd()))
			terminal := out == os.Stdout && err == nil && format == "table"

			if terminal && term.IsTerminal(int(os.Stdin.Fd())) {
				ctx, cancel := context.WithCancel(cmd.Context())
				defer cancel()
				p := &progress{checkup: c, ctx: ctx, cancel: cancel, width: width}
				if _, err = tea.NewProgram(p, tea.WithContext(cmd.Context())).Run(); err == nil {
					err = p.err
				}
			} else {
				err = c.run(cmd.Context())
			}
			if err != nil {
				return err
			}

			switch {
			case format == "json":
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				enc.SetEscapeHTML(false)
				err = enc.Encode(map[string]any{"data": map[string]any{"domain": c.domain, "checks": c.rows(true)}})
			case terminal:
				_, err = lipgloss.Fprintln(out, c.table(c.rows(verbose), width, 0)+"\n"+c.report(time.Since(start), min(width, 100)))
			default:
				if err = c.plain(out, c.rows(verbose)); err == nil {
					_, err = lipgloss.Fprint(out, "\n"+c.report(time.Since(start), 100))
				}
			}
			if err == nil && slices.ContainsFunc(c.checks, func(k check) bool { return k.Status == failed }) {
				return ErrUnhealthy
			}
			return err
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show every DNS record and host; with --all, also the domains that are not active")
	cmd.Flags().BoolVar(&every, "all", false, "Check every active domain")
	return cmd
}
