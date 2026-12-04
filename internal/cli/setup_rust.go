package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func setupRust(force, dryRun bool) int {
	app := manager.New()
	plan, err := app.RustPlanFor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		if provider := app.Provider("rust"); provider.Source == "host" {
			fmt.Printf("Rust:    host %s (%s)\n", provider.Path, provider.Version)
			fmt.Printf("Root:    %s\n", plan.Root)
			return 0
		}
		fmt.Printf("Rust:    %s\n", plan.Version)
		fmt.Printf("rustup:  %s (%s)\n", plan.RustupVersion, plan.Arch)
		fmt.Printf("URL:     %s\n", plan.URL)
		fmt.Printf("Targets: %s\n", strings.Join(plan.Targets, ", "))
		fmt.Printf("Root:    %s\n", plan.Root)
		return 0
	}
	result, err := app.InstallRust(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("rust:    %s\n", result.Version)
	fmt.Printf("rustup:  %s\n", result.RustupVersion)
	fmt.Printf("root:    %s\n", result.Root)
	fmt.Printf("targets: %s\n", strings.Join(result.Targets, ", "))
	if result.Already {
		fmt.Println("state:   already installed")
	}
	return 0
}
