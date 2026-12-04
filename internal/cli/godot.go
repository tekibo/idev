package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
)

type godotOptions struct {
	project string
	out     string
	preset  string
	force   bool
	dryRun  bool
	json    bool
	release bool
}

// Godot runs the Godot editor export and the xcode-arm build.
func Godot(args []string) int {
	if len(args) == 0 {
		return helptree.Show([]string{"godot"}, JSON)
	}
	command := args[0]
	if command == "-h" || command == "--help" {
		return helptree.Show([]string{"godot"}, JSON)
	}
	if wantsHelp(args[1:]) {
		return helptree.Show([]string{"godot", command}, JSON)
	}
	opts, err := parseGodotOptions(args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev godot: %v\n", err)
		return 2
	}
	switch command {
	case "setup":
		return godotSetup(opts)
	case "export", "build":
		return godotBuild(command, opts)
	case "doctor":
		return godotDoctor(opts)
	default:
		fmt.Fprintf(os.Stderr, "idev godot: unknown command %q\n", command)
		return 2
	}
}

func parseGodotOptions(args []string) (godotOptions, error) {
	opts := godotOptions{}
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--project":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("--project needs a directory")
			}
			opts.project = args[index]
		case "--out":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("--out needs a directory")
			}
			opts.out = args[index]
		case "--preset":
			index++
			if index >= len(args) {
				return opts, fmt.Errorf("--preset needs a name")
			}
			opts.preset = args[index]
		case "--force":
			opts.force = true
		case "--dry-run":
			opts.dryRun = true
		case "--json":
			opts.json = true
		case "--release":
			opts.release = true
		case "-h", "--help":
			return opts, fmt.Errorf("help")
		default:
			if opts.project == "" && args[index][0] != '-' {
				opts.project = args[index]
				continue
			}
			return opts, fmt.Errorf("unknown option %q", args[index])
		}
	}
	return opts, nil
}

func state(ok bool) string {
	if ok {
		return "installed"
	}
	return "missing"
}
