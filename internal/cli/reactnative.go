package cli

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/tekibo/idev/internal/manager"
)

// ReactNative runs the project React Native CLI through the protected arm.
// Delivery flags are consumed here; the CLI and its engine see the same
// arguments they did before, with only the simulator platform added to env.
func ReactNative(args []string) int {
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
