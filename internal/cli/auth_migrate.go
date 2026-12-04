package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func authMigrate(args []string) int {
	mode, adopt, asJSON := manager.AuthModeSymlink, false, false
	for _, arg := range args {
		switch arg {
		case "--bind":
			mode = manager.AuthModeBind
		case "--adopt":
			adopt = true
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev auth migrate [--bind] [--adopt] [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev auth migrate: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	result, err := app.Migrate(mode, adopt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev auth: %v\n", err)
		return app.ExitCode(err)
	}
	if asJSON {
		return printAuthJSON(result)
	}
	printAuthResult(result)
	if result.NeedsMount {
		return 2
	}
	return 0
}

func authConfirm(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev auth confirm [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev auth confirm: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	removed, err := app.Confirm()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev auth: %v\n", err)
		return app.ExitCode(err)
	}
	if asJSON {
		return printAuthJSON(map[string]string{"removed": removed})
	}
	fmt.Printf("auth: backup removed: %s\n", removed)
	return 0
}

func printAuthResult(result manager.AuthResult) {
	switch {
	case result.NeedsMount:
		fmt.Println("auth: private copy verified; run these host commands:")
		for _, command := range result.Commands {
			fmt.Println("  " + command)
		}
	case result.Migrated:
		fmt.Printf("auth: migrated to %s\n", result.Backup)
		if result.Backup != "" {
			fmt.Printf("auth: backup kept at %s; run idev auth confirm when satisfied\n", result.Backup)
		}
	case result.Adopted:
		fmt.Println("auth: recorded the current account state")
	case result.Already:
		fmt.Println("auth: state already migrated")
	default:
		fmt.Println("auth: no xtool token or pairing records to migrate")
	}
}

func printAuthJSON(value any) int {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev auth: %v\n", err)
		return 2
	}
	fmt.Println(string(data))
	return 0
}
