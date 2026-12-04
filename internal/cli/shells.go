package cli

import (
	"context"
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Capacitor runs the Capacitor shell actions (Ionic apps included).
func Capacitor(args []string) int { return shellCommand(manager.ShellCapacitor, args) }

// Ionic runs the Ionic front end on the Capacitor engine.
func Ionic(args []string) int { return shellCommand(manager.ShellIonic, args) }

// Cordova runs the Cordova shell actions.
func Cordova(args []string) int { return shellCommand(manager.ShellCordova, args) }

func shellCommand(kind string, args []string) int {
	if len(args) == 0 || wantsHelp(args) {
		return helptree.Show([]string{kind}, JSON)
	}
	action := args[0]
	if !validShellAction(kind, action) {
		fmt.Fprintf(os.Stderr, "idev %s: unknown action %q\n", kind, action)
		return 2
	}
	if len(args) == 2 && wantsHelp(args[1:]) {
		return helptree.Show([]string{kind, action}, JSON)
	}
	opts, err := parseShellArgs(args[1:])
	if err != nil {
		return helptree.Show([]string{kind, action}, JSON)
	}
	app := manager.New()
	plan, err := app.ShellPlanFor(app.Config.Project, kind, action)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev %s: %v\n", kind, err)
		return 2
	}
	plan.Device, plan.Release = opts.device, opts.release
	if opts.json {
		return printShellJSON(plan)
	}
	if opts.dryRun {
		printShellPlan(plan)
		return 0
	}
	ctx := context.Background()
	if err := app.RunShell(ctx, plan, os.Stdout, os.Stderr, opts.extra); err != nil {
		fmt.Fprintf(os.Stderr, "idev %s: %v\n", kind, err)
		return 1
	}
	return 0
}
