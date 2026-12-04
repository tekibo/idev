package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupMultiPlatform(force, dryRun bool) int {
	app := manager.New()
	spec := app.MultiPlatformXtoolPlan()
	if spec.Archive == "" || spec.SHA256 == "" {
		fmt.Fprintln(os.Stderr, "idev setup: the multi-platform xtool source pin is incomplete")
		return 1
	}
	if dryRun {
		fmt.Printf("xtool-mp: %s\n", spec.Pin)
		fmt.Printf("Repo:     %s\n", spec.Repo)
		fmt.Printf("Archive:  %s\n", spec.Archive)
		fmt.Printf("SHA:      %s\n", spec.SHA256)
		fmt.Printf("Root:     %s\n", spec.Root)
		return 0
	}
	result, err := app.InstallMultiPlatformXtool(context.Background(), force, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("xtool-mp: %s\n", result.Pin)
	fmt.Printf("Root:     %s\n", result.Root)
	if result.Already {
		fmt.Println("State:    already installed")
	}
	fmt.Println("Next:     idev sdk build <Xcode.xip> <outdir> --install")
	return 0
}
