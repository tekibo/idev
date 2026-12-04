package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupNode(force, dryRun bool) int {
	manager := manager.New()
	spec, err := manager.NodePlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		if provider := manager.Provider("node"); provider.Source == "host" {
			fmt.Printf("Node:     host %s (%s)\n", provider.Path, provider.Version)
			fmt.Printf("Root:     %s\n", spec.Root)
			return 0
		}
		fmt.Printf("Node:     %s\n", spec.Version)
		fmt.Printf("URL:      %s\n", spec.URL)
		fmt.Printf("SHA:      %s\n", spec.SHA256)
		fmt.Printf("SHASUMS:  %s\n", spec.ShasumsURL)
		fmt.Printf("SHA list: %s\n", spec.ShasumsSHA256)
		fmt.Printf("Root:     %s\n", spec.Root)
		return 0
	}
	result, err := manager.InstallNode(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("Node: %s\n", result.Version)
	fmt.Printf("Root: %s\n", result.Root)
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}
