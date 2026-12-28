package auth

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

func TestAuth(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, home)
	}

	var challenge string
	var calls []string
	redirect := false
	auth0 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if redirect && r.URL.Path != "/elsewhere" {
			http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
			return
		}
		_ = r.ParseForm()
		calls = append(calls, r.URL.Path+" "+r.Form.Get("grant_type")+r.Form.Get("token"))
		if r.Form.Get("client_id") != "client" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Form.Get("grant_type") == "authorization_code" &&
			(r.Form.Get("code") != "code" || oauth2.S256ChallengeFromVerifier(r.Form.Get("code_verifier")) != challenge) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		n := len(calls)
		_, _ = fmt.Fprintf(w, `{"access_token":"access%d","refresh_token":"refresh%d","token_type":"Bearer","expires_in":300}`, n, n)
	}))
	defer auth0.Close()

	t.Setenv("VERGECLOUD_AUTH_URL", auth0.URL)
	t.Setenv("VERGECLOUD_CLIENT_ID", "client")
	t.Setenv("VERGECLOUD_ENDPOINT", "https://api.test")
	t.Setenv("VERGECLOUD_API_KEY", "")

	callback := func(query url.Values, redirect string) (int, string) {
		resp, err := http.Get(redirect + "?" + query.Encode())
		if err != nil {
			t.Error(err)
			return 0, ""
		}
		defer func() { _ = resp.Body.Close() }()
		page, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(page)
	}
	deny := false
	openBrowser = func(target string) error {
		u, err := url.Parse(target)
		if err != nil {
			return err
		}
		q := u.Query()
		challenge = q.Get("code_challenge")
		if q.Get("audience") != "VergeCloud" || q.Get("code_challenge_method") != "S256" ||
			!strings.Contains(q.Get("scope"), "offline_access") {
			t.Errorf("authorize URL = %s", target)
		}
		if got, _ := callback(url.Values{"state": {"forged"}, "code": {"evil"}}, q.Get("redirect_uri")); got != http.StatusBadRequest {
			t.Errorf("forged state: status %d", got)
		}
		answer, title := url.Values{"state": {q.Get("state")}, "code": {"code"}}, "<h1>Login received</h1>"
		if deny {
			answer, title = url.Values{"state": {q.Get("state")}, "error": {"access_denied"}}, "<h1>Login failed</h1>"
		}
		if _, page := callback(answer, q.Get("redirect_uri")); !strings.Contains(page, title) {
			t.Errorf("callback page has no %s", title)
		}
		return nil
	}
	run := func(cmd *cobra.Command) error {
		cmd.SetArgs([]string{}) // nil means os.Args.
		cmd.SetErr(io.Discard)
		cmd.SetOut(io.Discard)
		return cmd.ExecuteContext(t.Context())
	}
	authorize := func(target string) (http.Header, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		err = Authorize(req)
		return req.Header, err
	}

	if _, err := authorize("https://api.test/x"); err == nil {
		t.Error("authorized without credentials")
	}
	deny = true
	if err := run(LoginCommand()); err == nil || !strings.Contains(err.Error(), "access_denied") {
		t.Errorf("denied login: %v", err)
	}
	deny = false
	if err := run(LoginCommand()); err != nil {
		t.Fatal(err)
	}
	if h, err := authorize("https://api.test/x"); err != nil || h.Get("Authorization") != "Bearer access1" {
		t.Errorf("after login: %v %v", h, err)
	}
	file, _ := sessionFile()
	if info, err := os.Stat(file); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("session file: %v %v", info, err)
	}

	// The token never goes to another endpoint, nor over plain HTTP.
	for _, target := range []string{"https://evil.test/x", "http://api.test/x"} {
		if h, err := authorize(target); err == nil || len(h) != 0 {
			t.Errorf("%s: %v %v", target, h, err)
		}
	}

	// An expired token is refreshed once and the rotated one is stored.
	s, err := load()
	if err != nil {
		t.Fatal(err)
	}
	s.Token.Expiry = time.Now().Add(-time.Hour)
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	redirect = true
	if _, err := authorize("https://api.test/x"); err == nil {
		t.Error("followed a redirect while refreshing")
	}
	redirect = false
	for range 2 {
		if h, err := authorize("https://api.test/x"); err != nil || h.Get("Authorization") != "Bearer access2" {
			t.Errorf("after refresh: %v %v", h, err)
		}
	}

	// The API key wins over the login.
	t.Setenv("VERGECLOUD_API_KEY", "key")
	if h, err := authorize("https://api.test/x"); err != nil || h.Get("X-API-Key") != "key" || h.Get("Authorization") != "" {
		t.Errorf("API key: %v %v", h, err)
	}
	if h, err := authorize("http://api.test/x"); err == nil || len(h) != 0 {
		t.Errorf("API key over plain HTTP: %v %v", h, err)
	}
	t.Setenv("VERGECLOUD_API_KEY", "")

	// A login that could not be revoked is kept for another try.
	redirect = true
	if err := run(LogoutCommand()); err == nil {
		t.Error("logged out without revoking")
	}
	if _, err := os.Stat(file); err != nil {
		t.Errorf("session file after a failed logout: %v", err)
	}
	redirect = false
	if err := run(LogoutCommand()); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("session file after logout: %v", err)
	}
	want := "/oauth/token authorization_code,/oauth/token refresh_token,/oauth/revoke refresh2"
	if got := strings.Join(calls, ","); got != want {
		t.Errorf("calls = %s, want %s", got, want)
	}

	t.Setenv("VERGECLOUD_ENDPOINT", "http://api.test")
	if err := run(LoginCommand()); err == nil {
		t.Error("logged in for a plain HTTP endpoint")
	}

	t.Setenv("VERGECLOUD_ENDPOINT", "https://api.test")
	t.Setenv("VERGECLOUD_AUTH_URL", "http://auth.test")
	if _, err := newSession(); err == nil {
		t.Error("accepted a plain HTTP auth server")
	}
	s.AuthURL = "http://auth.test"
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := load(); err == nil {
		t.Error("loaded a session with a plain HTTP auth server")
	}
}
