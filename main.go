// Command vergecloud is the VergeCloud command-line interface.
package main

import (
	"context"
	"errors"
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
	// One command per product; internal/sources/<product> is generated.
	cdnCommand := cdn.Command(auth.Authorize)
	cdnCommand.AddCommand(dashboard.CheckupCommand(auth.Authorize), dashboard.DiffCommand(auth.Authorize),
		dashboard.ExportCommand(auth.Authorize), dashboard.RestoreCommand(auth.Authorize))
	root.AddCommand(cdnCommand)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := fang.Execute(ctx, root,
		fang.WithVersion(version+" ("+commit+")"),
		fang.WithColorSchemeFunc(colors),
		fang.WithoutManpage(),
		// The default handler changes the case and punctuation of API errors.
		fang.WithErrorHandler(func(w io.Writer, styles fang.Styles, err error) {
			if errors.Is(err, dashboard.ErrUnhealthy) || errors.Is(err, dashboard.ErrDifferent) {
				return
			}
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
