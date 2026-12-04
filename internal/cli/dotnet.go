package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// Dotnet runs the .NET for iOS arm commands.
func Dotnet(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: idev dotnet <setup|build|doctor> [args...]")
		return 2
	}
	switch args[0] {
	case "setup":
		return dotnetSetup(args[1:])
	case "build":
		return dotnetBuild(args[1:])
	case "doctor":
		return dotnetDoctor(args[1:])
	case "-h", "--help":
		fmt.Println("Usage: idev dotnet <setup|build|doctor> [args...]")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "idev dotnet: unknown command %q\n", args[0])
		return 2
	}
}

func dotnetSetup(args []string) int {
	force, dryRun := false, false
	for _, arg := range args {
		switch arg {
		case "-f", "--force":
			force = true
		case "--dry-run":
			dryRun = true
		case "-h", "--help":
			fmt.Println("Usage: idev dotnet setup [--force] [--dry-run]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev dotnet setup: unknown option %q\n", arg)
			return 2
		}
	}
	return setupDotnet(force, dryRun)
}

func dotnetBuild(args []string) int {
	app := manager.New()
	rest, dryRun := []string{}, false
	for _, arg := range args {
		if arg == "--dry-run" {
			dryRun = true
			continue
		}
		rest = append(rest, arg)
	}
	if dryRun {
		fmt.Println(app.DotnetPreview(rest))
		return 0
	}
	command, err := app.DotnetCommand(rest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev dotnet: %v\n", err)
		return app.ExitCode(err)
	}
	err = app.RunCommand(context.Background(), command.Name, command.Args, command.Env, "",
		os.Stdin, os.Stdout, os.Stderr, JSON)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev dotnet: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}

func dotnetDoctor(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev dotnet doctor [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev dotnet doctor: unknown option %q\n", arg)
			return 2
		}
	}
	check := manager.New().DotnetDoctor()
	if asJSON {
		output, err := json.MarshalIndent(check, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev dotnet doctor: %v\n", err)
			return 2
		}
		fmt.Println(string(output))
	} else {
		fmt.Printf(".NET for iOS: %s\n", check.Status)
		if check.Version != "" {
			fmt.Printf("version: %s\n", check.Version)
		}
		if check.Detail != "" {
			fmt.Println(check.Detail)
		}
		if check.Hint != "" && !check.OK() {
			fmt.Println("next: " + check.Hint)
		}
	}
	if check.OK() {
		return 0
	}
	return 1
}
