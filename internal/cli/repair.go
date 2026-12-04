package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// Repair re-registers the private root after a move.
func Repair(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev repair [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev repair: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	result, err := app.Repair(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev repair: %v\n", err)
		return app.ExitCode(err)
	}
	if asJSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev repair: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
		return repairCode(result)
	}
	fmt.Printf("root: %s\n", result.Home)
	printAuthResult(result.Auth)
	for _, action := range result.Actions {
		line := fmt.Sprintf("%s: %s", action.ID, action.Status)
		if action.Path != "" {
			line += " " + action.Path
		}
		if action.Detail != "" {
			line += " (" + action.Detail + ")"
		}
		fmt.Println(line)
	}
	if len(result.BindPlan) > 0 {
		fmt.Println("bind fallback for stale paths (host admin; idev never elevates):")
		for _, command := range result.BindPlan {
			fmt.Println("  " + command)
		}
	}
	return repairCode(result)
}

func repairCode(result manager.RepairResult) int {
	if result.Auth.NeedsMount {
		return 2
	}
	return 0
}
