// Package auth authenticates API requests with an API key or an OAuth2 login.
package auth

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// clientID is the public Auth0 native client, set by GoReleaser. It is not a secret.
var clientID string

// httpClient never follows redirects: a 307 or 308 would resend the tokens to another address.
var httpClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

// session is what login stores. The token is only ever sent to Endpoint.
type session struct {
	Endpoint string        `json:"endpoint"`
	AuthURL  string        `json:"auth_url"`
	ClientID string        `json:"client_id"`
	Token    *oauth2.Token `json:"token"`
}

func (s *session) config() *oauth2.Config {
	return &oauth2.Config{
		ClientID: s.ClientID,
		Scopes:   []string{"openid", "profile", "email", "offline_access"},
		Endpoint: oauth2.Endpoint{
			AuthURL:   s.AuthURL + "/authorize",
			TokenURL:  s.AuthURL + "/oauth/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
}

// Authorize adds credentials to req: VERGECLOUD_API_KEY if set, else the stored login.
func Authorize(req *http.Request) error {
	if key := os.Getenv("VERGECLOUD_API_KEY"); key != "" {
		if req.URL.Scheme != "https" {
			return errors.New("VERGECLOUD_API_KEY needs an https VERGECLOUD_ENDPOINT")
		}
		req.Header.Set("X-API-Key", key)
		return nil
	}
	s, err := load()
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("not authenticated: run `vergecloud login` or set VERGECLOUD_API_KEY")
	}
	if err != nil {
		return err
	}
	if target := origin(req.URL); target != s.Endpoint {
		return fmt.Errorf("logged in to %s, not %s: run `vergecloud login` again", s.Endpoint, target)
	}

	ctx, cancel := context.WithTimeout(req.Context(), 30*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, httpClient)
	token, err := s.config().TokenSource(ctx, s.Token).Token()
	if err != nil {
		return fmt.Errorf("refresh login (run `vergecloud login` if it expired): %w", err)
	}
	if token.AccessToken != s.Token.AccessToken {
		// Refresh tokens rotate, so the new one must be kept.
		s.Token = token
		if err := s.save(); err != nil {
			return err
		}
	}
	token.SetAuthHeader(req)
	return nil
}

func newSession() (*session, error) {
	id := cmp.Or(os.Getenv("VERGECLOUD_CLIENT_ID"), clientID)
	if id == "" {
		return nil, errors.New("this build has no OAuth client ID: set VERGECLOUD_CLIENT_ID, or use VERGECLOUD_API_KEY")
	}
	endpoint, err := url.Parse(cmp.Or(os.Getenv("VERGECLOUD_ENDPOINT"), "https://api.vergecloud.com"))
	if err != nil {
		return nil, err
	}
	if endpoint.Scheme != "https" || endpoint.Host == "" {
		return nil, errors.New("login needs an https VERGECLOUD_ENDPOINT")
	}
	authURL := strings.TrimRight(cmp.Or(os.Getenv("VERGECLOUD_AUTH_URL"), "https://auth.vergecloud.com"), "/")
	if !secure(authURL) {
		return nil, errors.New("login needs an https VERGECLOUD_AUTH_URL")
	}
	return &session{
		Endpoint: origin(endpoint),
		AuthURL:  authURL,
		ClientID: id,
	}, nil
}

// secure reports whether credentials may be sent to raw: https, or http on this machine.
func secure(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback()
}

func origin(u *url.URL) string {
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

// ponytail: a 0600 file in the user's config directory; move to the OS keychain if required.
func sessionFile() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "vergecloud", "session.json"), err
}

func load() (*session, error) {
	file, err := sessionFile()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(file) //nolint:gosec // Fixed path in the user's config directory.
	if err != nil {
		return nil, err
	}
	var s session
	if err := json.Unmarshal(raw, &s); err != nil || s.Token == nil {
		return nil, fmt.Errorf("%s is corrupt: run `vergecloud login` again", file)
	}
	if !secure(s.AuthURL) {
		return nil, fmt.Errorf("%s has no https auth_url: run `vergecloud login` again", file)
	}
	return &s, nil
}

// save replaces the file atomically, so parallel commands never read half of it.
func (s *session) save() error {
	file, err := sessionFile()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), "session-*") // Created with mode 0600.
	if err != nil {
		return err
	}
	_, err = tmp.Write(raw)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), file)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
