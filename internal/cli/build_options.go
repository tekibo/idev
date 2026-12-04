package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func parseBuildArgs(args []string) (buildOptions, error) {
	opts := buildOptions{json: JSON}
	passthrough := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if passthrough {
			opts.args = append(opts.args, arg)
			continue
		}
		switch arg {
		case "--":
			passthrough = true
		case "--json":
			opts.json = true
		case "--dry-run":
			opts.dryRun = true
		case "-h", "--help":
			opts.help = true
		case "--project":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("--project needs a directory")
			}
			opts.project = args[index]
		default:
			opts.args = append(opts.args, arg)
		}
	}
	return opts, nil
}

func printBuildJSON(route manager.BuildRoute) int {
	data, err := json.MarshalIndent(route, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev build: %v\n", err)
		return 2
	}
	fmt.Println(string(data))
	if !route.Routed {
		return 2
	}
	return 0
}

func printBuildRoute(route manager.BuildRoute) {
	fmt.Printf("project: %s\nkind: %s\nlabel: %s\n", route.Project, route.Kind, route.Label)
	if route.Arm != "" {
		fmt.Printf("arm: %s\n", route.Arm)
	}
	if len(route.Command) > 0 {
		fmt.Printf("route: %s\n", strings.Join(route.Command, " "))
	}
	if route.Reason != "" {
		fmt.Printf("reason: %s\n", route.Reason)
	}
}
