package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func tvosInstall(args []string) int {
	opts, code := parseTvosOptions(args, true)
	if code >= 0 {
		return code
	}
	if opts.bundle == "" || opts.bundleID == "" {
		fmt.Fprintln(os.Stderr, "idev tvos install: --bundle and --bundle-id are required")
		return 2
	}
	transport, code := opts.transport()
	if code >= 0 {
		return code
	}
	app := manager.New()
	if err := app.RunTunnelInstall(context.Background(), opts.bundle, transport,
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev tvos install: %v\n", err)
		return app.ExitCode(err)
	}
	if err := app.RunTunnelLaunch(context.Background(), opts.bundleID, transport,
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev tvos launch: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}

func tvosLaunch(args []string) int {
	opts, code := parseTvosOptions(args, false)
	if code >= 0 {
		return code
	}
	if opts.bundleID == "" {
		fmt.Fprintln(os.Stderr, "idev tvos launch: --bundle-id is required")
		return 2
	}
	transport, code := opts.transport()
	if code >= 0 {
		return code
	}
	app := manager.New()
	if err := app.RunTunnelLaunch(context.Background(), opts.bundleID, transport,
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev tvos launch: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}
