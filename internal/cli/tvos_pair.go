package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/manager"
)

func tvosPair(args []string) int {
	app := manager.New()
	restore, err := app.PromptTerminal(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev tvos pair: %v\n", err)
		return 1
	}
	err = app.RunTunnelPair(context.Background(), args, os.Stdin, os.Stdout, os.Stderr, JSON)
	restoreErr := restore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev tvos pair: %v\n", err)
		return app.ExitCode(err)
	}
	if restoreErr != nil {
		fmt.Fprintf(os.Stderr, "idev tvos pair: restore terminal: %v\n", restoreErr)
		return 1
	}
	return 0
}
