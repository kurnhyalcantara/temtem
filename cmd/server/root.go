package main

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// Build metadata, injected via -ldflags at build time (see the Makefile). They
// default to "dev"/"none" for `go run` and unstamped builds.
var (
	buildVersion = "dev"
	buildCommit  = "none"
	buildDate    = "unknown"
)

func execute() {
	if err := newRootCmd().Execute(); err != nil {
		slog.Error("command failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// newRootCmd assembles the command tree. The root has no run behaviour of its own;
// `serve` runs the service.
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "temtem",
		Short:         "temtem service CLI",
		Long:          "temtem is a gRPC-first microservice. The serve command runs the gRPC server, its REST gateway, and the ops server.",
		Version:       buildVersion,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newServeCmd(), newVersionCmd(), newMigrateCmd())
	return root
}
