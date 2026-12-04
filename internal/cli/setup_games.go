package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func setupGames(force, dryRun bool) int {
	app := manager.New()
	spec, err := app.GodotPlanFor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("Games:     Godot %s (%s) + the Unity export driver\n", spec.Version, spec.Arch)
		fmt.Printf("Payload:   %s\n", app.Config.GamesPayload())
		fmt.Printf("Editor:    %s\n", spec.EditorPin.URL)
		fmt.Printf("SHA-256:   %s\n", spec.EditorPin.SHA256)
		fmt.Printf("Templates: %s\n", spec.Template.URL)
		fmt.Printf("SHA-256:   %s\n", spec.Template.SHA256)
		fmt.Println("Unity:     external; idev installs no Unity editor")
		return 0
	}
	if _, err := app.SetupPayloads(context.Background(), []string{"games"}, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	result, err := app.InstallGodot(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 1
	}
	fmt.Printf("godot:     %s\n", result.Version)
	fmt.Printf("editor:    %s\n", result.Editor)
	fmt.Printf("templates: %s\n", result.Templates)
	fmt.Println("unity:     external; install the Unity editor and set UNITY_EDITOR")
	if result.Already {
		fmt.Println("state:     already installed")
	}
	return 0
}
