package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Rust runs the private Rust iOS arm.
func Rust(args []string) int {
	if len(args) == 0 {
		return helptree.Show([]string{"rust"}, JSON)
	}
	switch args[0] {
	case "setup":
		return rustSetup(args[1:])
	case "build":
		return rustBuild(args[1:])
	case "-h", "--help":
		return helptree.Show([]string{"rust"}, JSON)
	default:
		fmt.Fprintf(os.Stderr, "idev rust: unknown command %q\n", args[0])
		return 2
	}
}

func rustSetup(args []string) int {
	check, force, asJSON, help := false, false, JSON, false
	for _, arg := range args {
		switch arg {
		case "--check":
			check = true
		case "--force":
			force = true
		case "--json":
			asJSON = true
		case "-h", "--help":
			help = true
		default:
			fmt.Fprintf(os.Stderr, "idev rust setup: unknown option %q\n", arg)
			return 2
		}
	}
	if help {
		return helptree.Show([]string{"rust", "setup"}, JSON)
	}
	app := manager.New()
	if check {
		return rustCheck(app, asJSON)
	}
	result, err := app.RustSetup(context.Background(), force, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rust setup: %v\n", err)
		return 1
	}
	if asJSON {
		return printRustJSON(result)
	}
	fmt.Printf("rust: %s\n", result.Version)
	fmt.Printf("rustup: %s\n", result.RustupVersion)
	fmt.Printf("root: %s\n", result.Root)
	fmt.Printf("targets: %s\n", strings.Join(result.Targets, ", "))
	if result.Already {
		fmt.Println("state: already installed")
	}
	return 0
}

func rustBuild(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		return helptree.Show([]string{"rust", "build"}, JSON)
	}
	app := manager.New()
	command, err := app.RustCommand(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rust build: %v\n", err)
		return 2
	}
	err = app.RunCommand(context.Background(), command.Name, command.Args, command.Env, "",
		os.Stdin, os.Stdout, os.Stderr, JSON)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rust build: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}

func printRustJSON(result manager.RustResult) int {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rust setup: %v\n", err)
		return 2
	}
	fmt.Println(string(data))
	return 0
}
