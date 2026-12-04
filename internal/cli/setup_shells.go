package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupShells(force, dryRun bool) int {
	app := manager.New()
	plan := app.ShellsPlan()
	if dryRun {
		fmt.Printf("Prefix:    %s\n", plan.Prefix)
		fmt.Printf("Manifest:  %s\n", plan.Manifest)
		fmt.Printf("Lock:      %s\n", plan.Lock)
		fmt.Printf("Node:      %s\n", plan.Node)
		fmt.Printf("npm:       %s\n", plan.Npm)
		fmt.Printf("capacitor: %s\n", plan.Versions["capacitor"])
		fmt.Printf("cordova:   %s\n", plan.Versions["cordova"])
		return 0
	}
	result, err := app.ShellsSetup(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("Prefix: %s\n", result.Prefix)
	for _, name := range []string{"capacitor", "cordova"} {
		fmt.Printf("%s: %s\n", name, result.Versions[name])
	}
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}
