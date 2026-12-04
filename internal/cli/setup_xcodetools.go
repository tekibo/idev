package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupXcodeTools(force, dryRun bool) int {
	manager := manager.New()
	spec, err := manager.XcodeToolsPlanFor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("Payload: %s (%s)\n", spec.Payload, spec.PayloadVersion)
		for _, tool := range spec.Tools {
			fmt.Printf("%-9s %s (%s)\n", tool.Name+":", tool.Version, tool.Repo)
			fmt.Printf("          commit %s\n", tool.Commit)
			fmt.Printf("          root   %s\n", tool.Root)
		}
		fmt.Printf("Commands: %s\n", spec.Bin)
		return 0
	}
	result, err := manager.InstallXcodeTools(context.Background(), force, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	for _, tool := range result.Tools {
		state := "already installed"
		if tool.New {
			state = "built"
		}
		fmt.Printf("%s: %s (%s)\n", tool.Name, tool.Version, state)
	}
	fmt.Printf("Commands: %s\n", result.Bin)
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}
