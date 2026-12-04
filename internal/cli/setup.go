package cli

import (
	"fmt"
	"os"
)

// setupCommand installs the selected setup groups and components.
func setupCommand(args []string) int {
	selection, args, expoSet, err := takeFlowSelection(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 2
	}
	options, help, err := parseSetupOptions(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev setup: %v\n", err)
		return 2
	}
	if help {
		fmt.Println(setupUsage)
		return 0
	}
	if options.asJSON && !(options.baseOnly && options.dryRun) {
		fmt.Fprintln(os.Stderr, "idev setup: --json requires --base --dry-run")
		return 2
	}
	if code := setupAuthPreflight(options.dryRun); code != 0 {
		return code
	}
	if !setupMigrate(options.dryRun) {
		return 1
	}
	return runSetup(options, selection, expoSet)
}
