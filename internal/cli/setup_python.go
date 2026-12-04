package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupPython(force, dryRun bool) int {
	manager := manager.New()
	spec, err := manager.PythonPlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("python: %s (%s)\n", spec.Version, spec.Arch)
		fmt.Printf("URL:   %s\n", spec.URL)
		fmt.Printf("SHA:   %s\n", spec.SHA256)
		fmt.Printf("Root:  %s\n", spec.Root)
		fmt.Printf("Bin:   %s\n", spec.Bin)
		fmt.Printf("Link:  %s\n", spec.Link)
		return 0
	}
	result, err := manager.InstallPython(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("python: %s\n", result.Version)
	fmt.Printf("Root:  %s\n", result.Root)
	fmt.Printf("Link:  %s\n", result.Link)
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}
