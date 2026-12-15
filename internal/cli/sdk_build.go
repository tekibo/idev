package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

const sdkBuildUsage = "Usage: idev sdk build <Xcode.xip|Xcode.app> <outdir> [--install] [--json]"

// SDKBuild builds the multi-platform SDK from a user-supplied Xcode.
func SDKBuild(args []string) int {
	opts := manager.SDKBuildOptions{}
	asJSON := false
	positional := make([]string, 0, 2)
	for _, arg := range args {
		switch arg {
		case "--install":
			opts.Install = true
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println(sdkBuildUsage)
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "idev sdk build: unknown option %q\n%s\n", arg, sdkBuildUsage)
				return 2
			}
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		fmt.Fprintln(os.Stderr, sdkBuildUsage)
		return 2
	}
	opts.XIP, opts.Out = positional[0], positional[1]
	app := manager.New()
	result, err := app.BuildSDK(context.Background(), opts, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev sdk build: %v\n", err)
		return app.ExitCode(err)
	}
	if asJSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev sdk build: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
		return 0
	}
	fmt.Printf("Bundle:    %s\n", result.Bundle)
	fmt.Printf("Stamp:     %s\n", result.Stamp)
	fmt.Printf("Platforms: %s\n", strings.Join(result.Platforms, ", "))
	if result.Installed {
		fmt.Println("Installed: yes")
	}
	if result.AppleDoubleRemoved > 0 {
		fmt.Printf("AppleDouble: %d macOS ._ files removed\n", result.AppleDoubleRemoved)
	}
	return 0
}
