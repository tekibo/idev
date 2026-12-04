package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

type buildOptions struct {
	project string
	dryRun  bool
	json    bool
	help    bool
	args    []string
}

// Build detects the project kind and runs its arm.
func Build(args []string) int {
	opts, err := parseBuildArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev build: %v\n", err)
		return 2
	}
	if opts.help {
		return helptree.Show([]string{"build"}, JSON)
	}
	app := manager.New()
	route := app.BuildRouteFor(opts.project)
	if route.Routed && len(opts.args) > 0 {
		route.Args = append(route.Args, opts.args...)
		route.Command = append(route.Command, opts.args...)
	}
	if opts.json {
		return printBuildJSON(route)
	}
	if opts.dryRun {
		printBuildRoute(route)
		if !route.Routed {
			return 2
		}
		return 0
	}
	if !route.Routed {
		fmt.Fprintf(os.Stderr, "idev build: %s\n", route.Reason)
		return 2
	}
	if err := os.Chdir(route.Project); err != nil {
		fmt.Fprintf(os.Stderr, "idev build: %v\n", err)
		return 2
	}
	armArgs := append([]string{}, route.Args...)
	switch route.Arm {
	case "xtool":
		return Swift(armArgs)
	case "rn":
		return ReactNative(armArgs)
	case "expo":
		return Expo(armArgs)
	case "flutter":
		return Flutter(armArgs)
	case "kmp":
		return KMP(armArgs)
	case "dotnet":
		return Dotnet(armArgs)
	case "rust":
		return Rust(armArgs)
	case "nativescript":
		return Nativescript(armArgs)
	case "godot":
		return Godot(armArgs)
	case "unity":
		return Unity(armArgs)
	case "capacitor":
		return Capacitor(armArgs)
	case "cordova":
		return Cordova(armArgs)
	case "xcodebuild":
		return XcodeBuild(armArgs)
	default:
		fmt.Fprintf(os.Stderr, "idev build: no arm for %q\n", route.Arm)
		return 2
	}
}
