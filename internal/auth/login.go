package auth

import (
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

// Auth0 matches the port of loopback callbacks, so these are registered on the
// client. Keep both lists in sync.
var callbackPorts = []string{"8976", "8977", "8978"}

//go:embed callback.html
var callbackHTML string

// callbackPage takes whether the login was received.
var callbackPage = template.Must(template.New("callback").Parse(callbackHTML))

var openBrowser = func(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

// LoginCommand signs in through the browser (authorization code flow with PKCE).
func LoginCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Log in through the browser",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			s, err := newSession()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Minute)
			defer cancel()
			if s.Token, err = login(ctx, cmd, s.config()); err != nil {
				return err
			}
			if err := s.save(); err != nil {
				return err
			}
			cmd.PrintErrln("Logged in to " + s.Endpoint)
			if os.Getenv("VERGECLOUD_API_KEY") != "" {
				cmd.PrintErrln("VERGECLOUD_API_KEY is set and takes precedence over this login.")
			}
			return nil
		},
	}
}

func login(ctx context.Context, cmd *cobra.Command, conf *oauth2.Config) (*oauth2.Token, error) {
	listener, err := listen()
	if err != nil {
		return nil, err
	}
	conf.RedirectURL = "http://" + listener.Addr().String() + "/callback"
	state, verifier := rand.Text(), oauth2.GenerateVerifier()

	type result struct {
		code string
		err  error
	}
	results := make(chan result, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state {
			http.Error(w, "Unknown login attempt.", http.StatusBadRequest)
			return
		}
		res := result{code: query.Get("code")}
		if res.code == "" {
			res.err = fmt.Errorf("login failed: %s: %s", query.Get("error"), query.Get("error_description"))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src https://assets.vergecloud.com")
		w.Header().Set("Referrer-Policy", "no-referrer") // The address holds the login code.
		w.Header().Set("Cache-Control", "no-store")
		_ = callbackPage.Execute(w, res.err == nil)
		select {
		case results <- res:
		default: // A result was already delivered.
		}
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.Serve(listener) }()
	defer func() {
		// Let the browser receive the page before the process exits.
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = server.Shutdown(stop)
	}()

	target := conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("audience", "VergeCloud"))
	cmd.PrintErrln("Opening the browser. If it does not open, visit:\n" + target)
	_ = openBrowser(target) // The URL is printed above.

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("login not completed: %w", ctx.Err())
	case res := <-results:
		if res.err != nil {
			return nil, res.err
		}
		return conf.Exchange(context.WithValue(ctx, oauth2.HTTPClient, httpClient), res.code, oauth2.VerifierOption(verifier))
	}
}

func listen() (net.Listener, error) {
	var errs []error
	for _, port := range callbackPorts {
		listener, err := net.Listen("tcp4", "127.0.0.1:"+port)
		if err == nil {
			return listener, nil
		}
		errs = append(errs, err)
	}
	return nil, errors.Join(errs...)
}

// LogoutCommand revokes the refresh token, then deletes the stored login. A login
// that could not be revoked is kept, so logout can be run again.
func LogoutCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Delete the stored login and revoke it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			s, loadErr := load()
			if errors.Is(loadErr, fs.ErrNotExist) {
				cmd.PrintErrln("Not logged in.")
				return nil
			}
			file, err := sessionFile()
			if err != nil {
				return err
			}
			if loadErr == nil {
				if err := s.revoke(cmd.Context()); err != nil {
					return fmt.Errorf("not logged out, try again or delete %s: %w", file, err)
				}
			}
			if err := os.Remove(file); err != nil {
				return err
			}
			if loadErr != nil {
				return fmt.Errorf("deleted, but not revoked: %w", loadErr)
			}
			cmd.PrintErrln("Logged out.")
			return nil
		},
	}
}

func (s *session) revoke(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	form := url.Values{"client_id": {s.ClientID}, "token": {s.Token.RefreshToken}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.AuthURL+"/oauth/revoke", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
