package cli

import (
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

// Auth reads the account, migrates the auth state, or confirms the backup.
// idev never logs in, logs out, rotates, or rewrites the token.
func Auth(args []string) int {
	if len(args) == 0 {
		return authStatus(nil)
	}
	switch args[0] {
	case "status":
		return authStatus(args[1:])
	case "migrate":
		return authMigrate(args[1:])
	case "confirm":
		return authConfirm(args[1:])
	case "-h", "--help":
		fmt.Println(authUsage)
		return 0
	case "login", "logout", "signin", "signout":
		fmt.Fprintln(os.Stderr, "idev auth: read-only; run xtool auth directly, then idev auth status")
		return 2
	default:
		fmt.Fprintf(os.Stderr, "idev auth: unknown command %q\n%s\n", args[0], authUsage)
		return 2
	}
}

const authUsage = "Usage: idev auth <status|migrate|confirm> [--json]"

func authStatus(args []string) int {
	asJSON := false
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "-h", "--help":
			fmt.Println("Usage: idev auth status [--json]")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "idev auth status: unknown option %q\n", arg)
			return 2
		}
	}
	app := manager.New()
	status, err := app.AuthStatus()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev auth: %v\n", err)
		return app.ExitCode(err)
	}
	if asJSON {
		return printAuthJSON(status)
	}
	fmt.Print(status.Raw)
	return 0
}
