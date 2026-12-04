package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupXcode(force, dryRun bool) int {
	manager := manager.New()
	spec, err := manager.XcodePlan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("sweetpad: %s\n", spec.SweetpadPin)
		fmt.Printf("URL:      %s\n", spec.SweetpadArchive.URL)
		fmt.Printf("SHA:      %s\n", spec.SweetpadArchive.SHA256)
		fmt.Printf("Payload:  %s (%s)\n", spec.Payload, spec.PayloadVersion)
		fmt.Printf("Sweetpad: %s\n", spec.SweetpadRoot)
		fmt.Printf("Commands: %s\n", spec.Bin)
		fmt.Printf("SDK view: %s\n", spec.SDKView)
		return 0
	}
	result, err := manager.InstallXcode(context.Background(), force, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("sweetpad: %s\n", spec.SweetpadPin)
	fmt.Printf("Payload:  %s\n", result.Payload)
	fmt.Printf("Commands: %s\n", result.Bin)
	if result.SDKReady {
		fmt.Printf("SDK view: %s\n", result.SDKView)
		fmt.Printf("SDK from: %s\n", result.SDKSource)
	} else {
		fmt.Fprintf(os.Stderr, "idev setup: the arm is installed without an SDK view (%s); run idev sdk status, then idev setup --xcode\n", result.SDKView)
	}
	if result.Already {
		fmt.Println("State: already installed")
	}
	return 0
}
