// Command vergecloud is the VergeCloud command-line interface.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"github.com/vergecloud/vergecloud-cli/internal/auth"
	"github.com/vergecloud/vergecloud-cli/internal/sources/cdn"
)

// Set by GoReleaser.
var (
	version = "dev"
	commit  = "none"
)

func main() {
	root := &cobra.Command{
		Use:     "vergecloud",
		Short:   "Manage VergeCloud from the command line",
		Version: version + " (" + commit + ")",
	}
	root.AddCommand(auth.LoginCommand(), auth.LogoutCommand())
	// One line per product; internal/sources/<product> is generated.
	root.AddCommand(cdn.Command(auth.Authorize))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := root.ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}
