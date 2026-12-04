package cli

import (
	"context"
	"fmt"
	"os"
	"syscall"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// ReactNative runs the project React Native CLI through the protected arm.
// Delivery flags are consumed here; the CLI and its engine see the same
// arguments they did before, with only the simulator platform added to env.
func ReactNative(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return helptree.Show([]string{"rn"}, JSON)
	}
	if len(args) > 1 && (args[1] == "-h" || args[1] == "--help") {
		return helptree.Show([]string{"rn", args[0]}, JSON)
	}
	app := manager.New()
	delivery, err := manager.ParseReactNativeDelivery(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rn: %v\n", err)
		return 2
	}
	command, err := app.ReactNativeCommandFor(delivery.Args, delivery.Env())
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rn: %v\n", err)
		return 2
	}
	if !JSON && !delivery.Archive {
		if err := os.Chdir(command.Dir); err != nil {
			fmt.Fprintf(os.Stderr, "idev rn: %v\n", err)
			return 2
		}
		argv := append([]string{command.Name}, command.Args...)
		if err := syscall.Exec(command.Name, argv, command.Env); err != nil {
			fmt.Fprintf(os.Stderr, "idev rn: %v\n", err)
			return 1
		}
	}
	err = app.RunCommand(context.Background(), command.Name, command.Args, command.Env, command.Dir,
		os.Stdin, os.Stdout, os.Stderr, JSON)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev rn: %v\n", err)
		return app.ExitCode(err)
	}
	if delivery.Archive {
		archive, err := app.ReactNativeArchiveCommand(delivery)
		return runUpstream("rn", app, archive, err)
	}
	return 0
}
