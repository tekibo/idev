package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

type nativescriptBuildOptions struct {
	project       string
	configuration string
	scheme        string
	device        bool
	dryRun        bool
	help          bool
	extra         []string
}

func nativescriptBuild(args []string) int {
	opts, err := parseNativescriptBuild(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript build: %v\n", err)
		return 2
	}
	if opts.help {
		fmt.Println("Usage: idev nativescript build [DIR] [--simulator|--device] [-c CONFIG] [--scheme NAME] [--dry-run] [-- XCODEBUILD_ARGS]")
		return 0
	}
	app := manager.New()
	buildOpts := manager.NativescriptBuildOptions{
		Project:       opts.project,
		Configuration: opts.configuration,
		Scheme:        opts.scheme,
		Device:        opts.device,
		Extra:         opts.extra,
	}
	commands, err := app.NativescriptBuildCommands(buildOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript build: %v\n", err)
		return 2
	}
	if opts.dryRun {
		for _, command := range commands {
			fmt.Println(command.Name + " " + strings.Join(command.Args, " "))
		}
		return 0
	}
	if err := runNativescriptCommand(app, "prepare", commands[0]); err != nil {
		return app.ExitCode(err)
	}
	commands, err = app.NativescriptBuildCommands(buildOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript build: %v\n", err)
		return app.ExitCode(err)
	}
	if len(commands) < 2 {
		fmt.Fprintln(os.Stderr, "idev nativescript build: prepare wrote no platforms/ios project")
		return 1
	}
	if err := runNativescriptCommand(app, "build", commands[1]); err != nil {
		return app.ExitCode(err)
	}
	return 0
}

func runNativescriptCommand(app *manager.App, label string, command manager.UpstreamCommand) error {
	if err := app.RunCommand(context.Background(), command.Name, command.Args, command.Env, "",
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev nativescript %s: %v\n", label, err)
		return err
	}
	return nil
}

func parseNativescriptBuild(args []string) (nativescriptBuildOptions, error) {
	opts := nativescriptBuildOptions{configuration: "Debug"}
	passthrough := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if passthrough {
			opts.extra = append(opts.extra, arg)
			continue
		}
		switch arg {
		case "--":
			passthrough = true
		case "--dry-run":
			opts.dryRun = true
		case "--device":
			opts.device = true
		case "--simulator":
			opts.device = false
		case "-c", "--configuration":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			opts.configuration = args[index]
		case "--scheme":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("--scheme needs a value")
			}
			opts.scheme = args[index]
		case "-h", "--help":
			opts.help = true
		default:
			if strings.HasPrefix(arg, "-") {
				opts.extra = append(opts.extra, arg)
				continue
			}
			opts.project = arg
		}
	}
	return opts, nil
}
