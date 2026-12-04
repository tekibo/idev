package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func godotSetup(opts godotOptions) int {
	app := manager.New()
	spec, err := app.GodotPlanFor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev godot: %v\n", err)
		return 1
	}
	if opts.dryRun {
		printGodotPlan(spec)
		return 0
	}
	result, err := app.InstallGodot(context.Background(), opts.force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev godot: %v\n", err)
		return 1
	}
	fmt.Printf("godot:     %s\n", result.Version)
	fmt.Printf("editor:    %s\n", result.Editor)
	fmt.Printf("templates: %s\n", result.Templates)
	if result.Already {
		fmt.Println("state:     already installed")
	}
	return 0
}

func printGodotPlan(spec manager.GodotSpec) {
	fmt.Printf("Godot:     %s (%s)\n", spec.Version, spec.Arch)
	fmt.Printf("Editor:    %s\n", spec.EditorPin.URL)
	fmt.Printf("SHA-256:   %s\n", spec.EditorPin.SHA256)
	fmt.Printf("Templates: %s\n", spec.Template.URL)
	fmt.Printf("SHA-256:   %s\n", spec.Template.SHA256)
	fmt.Printf("Root:      %s\n", spec.Root)
}

func godotDoctor(opts godotOptions) int {
	app := manager.New()
	status := app.GodotStatusCheck()
	if opts.json {
		return printJSON(status)
	}
	fmt.Printf("godot:     %s\n", status.Version)
	fmt.Printf("editor:    %s (%s)\n", status.Editor, state(status.Installed))
	fmt.Printf("templates: %s (ios.zip %s)\n", status.Templates, state(status.IOSTemplate))
	if status.PinMismatch {
		fmt.Println("warning:   the installed version differs from the pinned release")
	}
	if !status.Installed || !status.IOSTemplate {
		fmt.Println("next:      idev godot setup")
	}
	return 0
}
