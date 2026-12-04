package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Nativescript runs the NativeScript arm commands.
func Nativescript(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: idev nativescript <setup|prepare|build|doctor> [args...]")
		return 2
	}
	switch args[0] {
	case "setup":
		return nativescriptSetup(args[1:])
	case "prepare":
		return nativescriptPrepare(args[1:])
	case "build":
		return nativescriptBuild(args[1:])
	case "doctor":
		return nativescriptDoctor(args[1:])
	case "-h", "--help":
		return helptree.Show([]string{"nativescript"}, JSON)
	default:
		fmt.Fprintf(os.Stderr, "idev nativescript: unknown command %q\n", args[0])
		return 2
	}
}

func nativescriptPrepare(args []string) int {
	dir, dryRun := "", false
	for _, arg := range args {
		switch arg {
		case "--dry-run":
			dryRun = true
		case "-h", "--help":
			fmt.Println("Usage: idev nativescript prepare [DIR] [--dry-run]")
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "idev nativescript prepare: unknown option %q\n", arg)
				return 2
			}
			dir = arg
		}
	}
	app := manager.New()
	if dryRun {
		args := []string{}
		if dir != "" {
			args = append(args, dir)
		}
		fmt.Println(app.NativescriptPreview("prepare.sh", args))
		return 0
	}
	command, err := app.NativescriptPrepareCommand(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript prepare: %v\n", err)
		return 2
	}
	if err := app.RunCommand(context.Background(), command.Name, command.Args, command.Env, "",
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript prepare: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}
