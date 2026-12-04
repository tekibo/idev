package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func nativescriptSetup(args []string) int {
	dryRun, generator := false, false
	for _, arg := range args {
		switch arg {
		case "--dry-run":
			dryRun = true
		case "--generator":
			generator = true
		case "-h", "--help":
			fmt.Println("Usage: idev nativescript setup [--generator] [--dry-run]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev nativescript setup: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	plan := app.NativescriptSetupPlan()
	if dryRun {
		fmt.Printf("Payload:   %s\n", plan.Payload)
		fmt.Printf("Version:   %s\n", plan.Version)
		fmt.Printf("Source:    %s @ %s\n", plan.Repo, plan.Commit)
		fmt.Printf("Generator: %s\n", plan.Generator)
		fmt.Printf("Node:      %s\n", plan.Node)
		fmt.Printf("Python:    %s\n", plan.Python)
		fmt.Printf("Pod:       %s\n", plan.Pod)
		fmt.Printf("Xcode:     %s\n", plan.Xcode)
		return 0
	}
	result, err := app.InstallNativescript(context.Background(), os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript setup: %v\n", err)
		return 1
	}
	fmt.Printf("payload:   %s\n", result.Payload)
	if result.Already {
		fmt.Println("state:     already installed")
	}
	if generator {
		command, err := app.NativescriptGeneratorCommand()
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev nativescript setup: %v\n", err)
			return 1
		}
		if err := app.RunCommand(context.Background(), command.Name, command.Args, command.Env, "",
			os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
			fmt.Fprintf(os.Stderr, "idev nativescript setup: %v\n", err)
			return app.ExitCode(err)
		}
	}
	return printNativescriptStatus(app)
}

func printNativescriptStatus(app *manager.App) int {
	status := app.NativescriptStatus()
	lines := []struct {
		label string
		ok    bool
		hint  string
	}{
		{"payload", status.Payload, "idev nativescript setup"},
		{"node", status.Node, "idev setup --node"},
		{"python", status.Python, "idev setup --python"},
		{"pod", status.Pod, "idev setup --cocoapods"},
		{"xcodeproj gem", status.Xcodeproj, "idev setup --cocoapods"},
		{"xcode arm", status.Xcode, "idev setup --xcode"},
		{"metadata generator", status.Generator, "idev nativescript setup --generator"},
	}
	failed := false
	for _, line := range lines {
		state := "ok"
		if !line.ok {
			state = "missing (" + line.hint + ")"
			if line.label != "metadata generator" {
				failed = true
			}
		}
		fmt.Printf("%-19s %s\n", line.label+":", state)
	}
	if status.Provenance != "" {
		fmt.Printf("generator source:  %s\n", strings.Split(status.Provenance, "\n")[0])
	}
	if failed {
		return 1
	}
	return 0
}
