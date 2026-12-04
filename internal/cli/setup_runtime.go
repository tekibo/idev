package cli

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func setupRuntime(force, dryRun bool) int {
	m := manager.New()
	spec, err := m.RuntimePlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("Base:    %s\n", spec.Base)
		fmt.Printf("Arch:    %s\n", spec.Arch)
		fmt.Printf("Root:    %s\n", spec.Root)
		fmt.Printf("Loader:  %s\n", spec.Loader)
		fmt.Printf("Packages: %d\n", len(spec.Packages))
		names := make([]string, 0, len(spec.Components))
		for name := range spec.Components {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Printf("%s: %s\n", name, spec.Components[name].Version)
		}
		return 0
	}
	result, err := m.InstallRuntime(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("runtime: %s %s\n", result.Base, result.Arch)
	fmt.Printf("Root:    %s\n", result.Root)
	fmt.Printf("Packages: %d\n", result.Packages)
	fmt.Printf("Bins:    %s\n", strings.Join(runtimeBins(result), ", "))
	if result.Already {
		fmt.Println("State:  already installed")
	}
	return 0
}

func runtimeBins(result manager.RuntimeResult) []string {
	names := make([]string, 0, len(result.Versions))
	for name := range result.Versions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
