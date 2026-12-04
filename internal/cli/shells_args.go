package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

type shellOptions struct {
	dryRun, json, device, release bool
	extra                         []string
}

func parseShellArgs(args []string) (shellOptions, error) {
	opts := shellOptions{json: JSON}
	passthrough := false
	for _, arg := range args {
		if passthrough {
			opts.extra = append(opts.extra, arg)
			continue
		}
		switch arg {
		case "--":
			passthrough = true
		case "--json":
			opts.json = true
		case "--dry-run":
			opts.dryRun = true
		case "--device":
			opts.device = true
		case "--release":
			opts.release = true
		case "-h", "--help":
			return opts, fmt.Errorf("use idev help")
		default:
			opts.extra = append(opts.extra, arg)
		}
	}
	return opts, nil
}

func validShellAction(kind, action string) bool {
	switch kind {
	case manager.ShellCapacitor, manager.ShellIonic:
		return action == manager.ShellAdd || action == manager.ShellSync || action == manager.ShellBuild
	case manager.ShellCordova:
		return action == manager.ShellAdd || action == manager.ShellPrepare || action == manager.ShellBuild
	}
	return false
}

func printShellJSON(plan manager.ShellPlan) int {
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev shells: %v\n", err)
		return 2
	}
	fmt.Println(string(data))
	return 0
}

func printShellPlan(plan manager.ShellPlan) {
	fmt.Printf("kind: %s\nproject: %s\nnative: %s\naction: %s\ncli: %s (%s)\n",
		plan.Kind, plan.Project, plan.NativeDir, plan.Action, plan.CLI, plan.CLIVersion)
	if plan.Local {
		fmt.Println("cli source: project node_modules")
	} else {
		fmt.Println("cli source: private npm prefix")
	}
	fmt.Printf("steps: %s\n", strings.Join(plan.Steps, "; "))
}
