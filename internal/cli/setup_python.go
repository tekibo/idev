package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupPythonStep(pythonOnly, pymobileOnly, cocoapodsOnly, payloadsOnly bool, b8 []string,
	force, dryRun bool) (int, bool) {
	if !pythonOnly {
		return 0, false
	}
	if cocoapodsOnly || payloadsOnly || len(b8) > 0 {
		fmt.Fprintln(os.Stderr, "idev setup: --python runs as its own setup step")
		return 2, true
	}
	if pymobileOnly {
		return setupPymobile(force, dryRun), true
	}
	return setupPython(force, dryRun), true
}

func setupPython(force, dryRun bool) int {
	manager := manager.New()
	spec, err := manager.PythonPlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		if provider := manager.Provider("python"); provider.Source == "host" {
			fmt.Printf("python: host %s (%s)\n", provider.Path, provider.Version)
			fmt.Printf("Root:   %s\n", spec.Root)
			return 0
		}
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
