// Command vergecloud is the VergeCloud command-line interface.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"strings"

	"charm.land/fang/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/vergecloud/vergecloud-cli/internal/auth"
	"github.com/vergecloud/vergecloud-cli/internal/dashboard"
	"github.com/vergecloud/vergecloud-cli/internal/sources/cdn"
)

// Set by GoReleaser.
var (
	version = "dev"
	commit  = "none"
)

func main() {
	root := &cobra.Command{
		Use:   "vergecloud",
		Short: "Manage VergeCloud from the command line",
		Long:  "Manage VergeCloud from the command line. Run it alone in a terminal to open the dashboard.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
				return cmd.Help()
			}
			return dashboard.Run(cmd.Context(), auth.Authorize)
		},
	}
	root.AddCommand(auth.LoginCommand(), auth.LogoutCommand())
	// One line per product; internal/sources/<product> is generated.
	root.AddCommand(cdn.Command(auth.Authorize))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := fang.Execute(ctx, root,
		fang.WithVersion(version+" ("+commit+")"),
		fang.WithColorSchemeFunc(colors),
		fang.WithoutManpage(),
		// The default handler changes the case and punctuation of API errors.
		fang.WithErrorHandler(func(w io.Writer, styles fang.Styles, err error) {
			_, _ = lipgloss.Fprintln(w, styles.ErrorHeader.String()+"\n\n  "+strings.ReplaceAll(err.Error(), "\n", "\n  ")+"\n")
		}),
	)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

func colors(c lipgloss.LightDarkFunc) fang.ColorScheme {
	s := fang.DefaultColorScheme(c)
	s.Title, s.Program, s.Command = dashboard.Brand, dashboard.Brand, dashboard.Brand
	s.Flag, s.QuotedString = dashboard.Amber, dashboard.Amber
	s.ErrorHeader[1] = dashboard.Ember
	return s
}
