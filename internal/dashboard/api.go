package dashboard

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// text is any JSON scalar as printable text. Control characters are dropped, so
// API data cannot send escape codes to the terminal.
type text string

func (t *text) UnmarshalJSON(raw []byte) error {
	s := string(raw)
	switch raw[0] {
	case '"':
		if err := json.Unmarshal(raw, &s); err != nil {
			return err
		}
	case 'n', '{', '[':
		s = ""
	}
	*t = text(clean(s))
	return nil
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
}

func (t text) on() bool { return t == "true" || t == "on" || t == "1" || t == "active" }

type domain struct {
	Name   text `json:"domain"`
	Type   text `json:"type"`
	Status text `json:"status"`
	Plan   struct {
		Name text `json:"name"`
	} `json:"plan"`
}

type point struct {
	Date  text    `json:"date"`
	Total float64 `json:"total"`
}

// series is one report. Err is kept per report, so one failure leaves the others visible.
type series struct {
	Err    error
	Total  float64
	Points []point
}

type overview struct {
	Requests, Visitors, Latency, Attacks series
	Codes                                [4]float64 // 2xx to 5xx
}

type record struct {
	ID    text            `json:"id"`
	Type  text            `json:"type"`
	Name  text            `json:"name"`
	Value json.RawMessage `json:"value"`
	TTL   text            `json:"ttl"`
	Cloud text            `json:"cloud"`

	Upstream text `json:"upstream_https"`
}

type recordValue struct {
	IP          text `json:"ip"`
	Priority    text `json:"priority"`
	Host        text `json:"host"`
	Target      text `json:"target"`
	Location    text `json:"location"`
	Domain      text `json:"domain"`
	Tag         text `json:"tag"`
	Value       text `json:"value"`
	Text        text `json:"text"`
	Certificate text `json:"certificate"`
	Port        text `json:"port"`
}

type certificate struct {
	Type    text   `json:"type"`
	KeyType text   `json:"key_type"`
	Active  text   `json:"active"`
	Domains []text `json:"domain_names"`
	Issuer  text   `json:"issuer"`
	Expiry  text   `json:"expiry_date"`
}

type tls struct {
	Status       text          `json:"ssl_status"`
	Mode         text          `json:"certificate_mode"`
	Version      text          `json:"tls_version"`
	HSTS         text          `json:"hsts_status"`
	Redirect     text          `json:"https_redirect"`
	QUIC         text          `json:"quic_status"`
	Certificates []certificate `json:"certificates"`
}

type rule struct {
	Name     text `json:"name"`
	Filter   text `json:"filter_expr"`
	Action   text `json:"action"`
	Enabled  text `json:"is_enabled"`
	Priority text `json:"priority"`
}

type security struct {
	Rules    []rule
	Firewall struct {
		Enabled text `json:"is_enabled"`
		Default text `json:"default_action"`
	}
	WAF struct {
		Enabled  text `json:"is_enabled"`
		Mode     text `json:"mode"`
		Packages []struct {
			Enabled text `json:"is_enabled"`
		} `json:"packages"`
	}
}

type caching struct {
	Status      text `json:"cache_status"`
	MaxAge      text `json:"cache_max_age"`
	Browser     text `json:"cache_browser"`
	Development text `json:"cache_developer_mode"`
	Uptime      text `json:"cache_consistent_uptime"`
	MaxSize     text `json:"cache_max_size"`
}

type client struct {
	endpoint  string
	authorize func(*http.Request) error
	mu        sync.Mutex // Refresh tokens rotate, so only one request may refresh at a time.
	http      http.Client
}

func newClient(authorize func(*http.Request) error) *client {
	return &client{
		endpoint:  strings.TrimRight(cmp.Or(os.Getenv("VERGECLOUD_ENDPOINT"), "https://api.vergecloud.com"), "/"),
		authorize: authorize,
		http: http.Client{
			Timeout: 30 * time.Second,
			// Go forwards custom headers across hosts, so a redirect could leak the API key.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (c *client) get(ctx context.Context, path string, data any) error {
	return c.do(ctx, http.MethodGet, path, "", data)
}

// do decodes the "data" field of a response into data, unless data is nil.
func (c *client) do(ctx context.Context, method, path, body string, data any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+"/cdn/v1"+path, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "vergecloud-cli")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	c.mu.Lock()
	err = c.authorize(req)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	// The API did nothing for a request over its rate limit, so every method can be sent again.
	for try := 0; err == nil && resp.StatusCode == http.StatusTooManyRequests && try < 3; try++ {
		_ = resp.Body.Close()
		wait := 2 * time.Second << try
		after := resp.Header.Get("Retry-After")
		if seconds, err := strconv.Atoi(after); err == nil {
			wait = time.Duration(min(seconds, 60)) * time.Second
		} else if at, err := http.ParseTime(after); err == nil {
			wait = time.Until(at)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(wait, time.Minute)):
		}
		req.Body, _ = req.GetBody()
		c.mu.Lock()
		err = c.authorize(req) // The token may have expired during the wait.
		c.mu.Unlock()
		if err != nil {
			return err
		}
		resp, err = c.http.Do(req)
	}
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		var body struct {
			Message text `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return fmt.Errorf("%s (status %d)", cmp.Or(string(body.Message), "API error"), resp.StatusCode)
	}
	if data == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(&struct {
		Data any `json:"data"`
	}{data}); err != nil {
		return fmt.Errorf("unexpected response from %s: %w", req.URL.Path, err)
	}
	return nil
}

// pageSize is the most the API allows for domains.
const pageSize = 500

// all fetches every page of a list.
func all[T any](ctx context.Context, c *client, path string) ([]T, error) {
	var list []T
	for page := 1; ; page++ {
		var items []T
		if err := c.get(ctx, fmt.Sprintf("%s?per_page=%d&page=%d", path, pageSize, page), &items); err != nil {
			return nil, err
		}
		list = append(list, items...)
		if len(items) < pageSize {
			return list, nil
		}
	}
}

func (c *client) domains(ctx context.Context) (any, error) {
	return all[domain](ctx, c, "/domains")
}

func (c *client) overview(ctx context.Context, name, period string) (any, error) {
	var o overview
	var wg sync.WaitGroup
	report := func(s *series, kind string, data any, done func()) {
		wg.Go(func() {
			if s.Err = c.get(ctx, "/reports/"+name+"/"+kind+"?period="+period, data); s.Err == nil {
				done()
			}
		})
	}

	var status struct {
		Statistics struct {
			Codes struct {
				C2 float64 `json:"2xx_sum"`
				C3 float64 `json:"3xx_sum"`
				C4 float64 `json:"4xx_sum"`
				C5 float64 `json:"5xx_sum"`
			} `json:"status_codes"`
		} `json:"statistics"`
		Charts struct {
			Codes []struct {
				Date text    `json:"date"`
				C2   float64 `json:"2xx"`
				C3   float64 `json:"3xx"`
				C4   float64 `json:"4xx"`
				C5   float64 `json:"5xx"`
			} `json:"status_code"`
		} `json:"charts"`
	}
	report(&o.Requests, "status", &status, func() {
		s := status.Statistics.Codes
		o.Codes = [4]float64{s.C2, s.C3, s.C4, s.C5}
		o.Requests.Total = s.C2 + s.C3 + s.C4 + s.C5
		for _, p := range status.Charts.Codes {
			o.Requests.Points = append(o.Requests.Points, point{p.Date, p.C2 + p.C3 + p.C4 + p.C5})
		}
	})

	var visitors struct {
		Statistics struct {
			Visitors struct {
				Total float64 `json:"total_visitors"`
			} `json:"visitors"`
		} `json:"statistics"`
		Charts struct {
			Visitors []point `json:"visitors"`
		} `json:"charts"`
	}
	report(&o.Visitors, "visitors", &visitors, func() {
		o.Visitors.Total, o.Visitors.Points = visitors.Statistics.Visitors.Total, visitors.Charts.Visitors
	})

	var attacks struct {
		Statistics struct {
			Attacks struct {
				Total float64 `json:"total_attacks"`
			} `json:"attacks"`
		} `json:"statistics"`
		Charts struct {
			Attacks []point `json:"attacks"`
		} `json:"charts"`
	}
	report(&o.Attacks, "attacks", &attacks, func() {
		o.Attacks.Total, o.Attacks.Points = attacks.Statistics.Attacks.Total, attacks.Charts.Attacks
	})

	var latency struct {
		Charts struct {
			Times []point `json:"response_times"`
		} `json:"charts"`
	}
	report(&o.Latency, "response-time", &latency, func() {
		o.Latency.Points = latency.Charts.Times
		n := 0.0
		for _, p := range o.Latency.Points {
			if p.Total > 0 { // Intervals without traffic report 0.
				o.Latency.Total += p.Total
				n++
			}
		}
		o.Latency.Total /= max(n, 1)
	})

	wg.Wait()
	if o.Requests.Err != nil && o.Visitors.Err != nil && o.Attacks.Err != nil && o.Latency.Err != nil {
		return nil, o.Requests.Err
	}
	return o, nil
}

func (c *client) records(ctx context.Context, name string) (any, error) {
	return all[record](ctx, c, "/dns/"+name+"/records")
}

func (c *client) tls(ctx context.Context, name string) (any, error) {
	var s tls
	err := c.get(ctx, "/ssl/"+name, &s)
	return s, err
}

func (c *client) security(ctx context.Context, name string) (any, error) {
	var s security
	var err error
	if s.Rules, err = all[rule](ctx, c, "/firewall/"+name+"/rules"); err != nil {
		return nil, err
	}
	if err := c.get(ctx, "/firewall/"+name+"/settings", &s.Firewall); err != nil {
		return nil, err
	}
	err = c.get(ctx, "/waf/"+name+"/settings", &s.WAF)
	return s, err
}

func (c *client) caching(ctx context.Context, name string) (any, error) {
	var s caching
	err := c.get(ctx, "/caching/"+name, &s)
	return s, err
}

// load fetches one tab of a domain.
func (c *client) load(ctx context.Context, d domain, tab int, period string) (any, error) {
	name := url.PathEscape(string(d.Name))
	switch tab {
	case tabDNS:
		return c.records(ctx, name)
	case tabTLS:
		return c.tls(ctx, name)
	case tabSecurity:
		return c.security(ctx, name)
	case tabCaching:
		return c.caching(ctx, name)
	}
	return c.overview(ctx, name, period)
}

// values decodes the value of a DNS record. The API sends a list for A and
// AAAA, and an object with type-specific fields for the rest.
func (r record) values() []recordValue {
	var list []recordValue
	if raw := bytes.TrimSpace(r.Value); len(raw) > 0 && raw[0] == '[' {
		_ = json.Unmarshal(raw, &list)
	} else {
		var one recordValue
		_ = json.Unmarshal(raw, &one)
		list = append(list, one)
	}
	return list
}

// target is the value of a DNS record on one line.
func (r record) target() string {
	var out []string
	for _, v := range r.values() {
		var parts []string
		for _, t := range []text{v.IP, v.Priority, v.Host, v.Target, v.Location, v.Domain, v.Tag, v.Value, v.Text, v.Certificate} {
			if t != "" {
				parts = append(parts, string(t))
			}
		}
		s := strings.Join(parts, " ")
		if v.Port != "" && v.Port != "0" {
			s += " port " + string(v.Port)
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}
