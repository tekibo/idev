package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupDotnet(force, dryRun bool) int {
	app := manager.New()
	spec, err := app.DotnetPlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf(".NET SDK: %s (channel %s)\n", spec.Version, spec.Channel)
		fmt.Printf("URL:      %s\n", spec.URL)
		fmt.Printf("SHA:      %s\n", spec.SHA256)
		fmt.Printf("Root:     %s\n", spec.Root)
		fmt.Printf("Payload:  %s\n", spec.Payload)
		printDotnetWorkload(app, spec)
		return 0
	}
	result, err := app.InstallDotnet(context.Background(), force, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf(".NET SDK: %s\n", result.Version)
	fmt.Printf("Workload: %s\n", result.WorkloadVersion)
	fmt.Printf("Root:     %s\n", result.Root)
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}

func printDotnetWorkload(app *manager.App, spec manager.DotnetSpec) {
	sdkRoot := app.Config.SDKRoot()
	fmt.Printf("SDK:      %s\n", sdkRoot)
	version, err := app.DotnetSDKVersion()
	if err != nil {
		fmt.Printf("iOS:      %v\n", err)
		fmt.Printf("Workload: %s (pinned for iOS %s)\n", spec.Workload.Version, spec.Workload.IOSVersion)
		return
	}
	fmt.Printf("iOS:      %s\n", version)
	if spec.Workload.MatchesSDK(version) {
		fmt.Printf("Workload: %s (pinned)\n", spec.Workload.Version)
	} else {
		fmt.Printf("Workload: newest stable for iOS %s (NuGet hash checked)\n", version)
	}
}
