package cli

import (
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

type unityOptions struct {
	project string
	out     string
	device  bool
	dryRun  bool
	json    bool
}

// Unity runs the external Unity editor export and the xcode-arm build.
func Unity(args []string) int {
	if len(args) == 0 {
		return helptree.Show([]string{"unity"}, JSON)
	}
	command := args[0]
	if command == "-h" || command == "--help" {
		return helptree.Show([]string{"unity"}, JSON)
	}
	if wantsHelp(args[1:]) {
		return helptree.Show([]string{"unity", command}, JSON)
	}
	opts, err := parseUnityOptions(args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev unity: %v\n", err)
		return 2
	}
	switch command {
	case "setup":
		return unitySetup()
	case "export", "build":
		return unityBuild(command, opts)
	case "doctor":
		return unityDoctor(opts)
	default:
		fmt.Fprintf(os.Stderr, "idev unity: unknown command %q\n", command)
		return 2
	}
}

func parseUnityOptions(args []string) (unityOptions, error) {
	opts := unityOptions{}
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
		case "--device":
			opts.device = true
		case "--dry-run":
			opts.dryRun = true
		case "--json":
			opts.json = true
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

// unitySetup refuses to install Unity: the editor and its license are external.
func unitySetup() int {
	fmt.Fprintln(os.Stderr, "idev unity: Unity is external and is never installed by idev.")
	fmt.Fprintln(os.Stderr, "  install the editor for Linux with the Unity Hub or Unity's CLI (iOS Build Support),")
	fmt.Fprintln(os.Stderr, "  activate a license, then set UNITY_EDITOR to its Editor/Unity binary.")
	fmt.Fprintln(os.Stderr, "  A default install at ~/Unity/Hub/Editor/<version>/Editor/Unity is found automatically.")
	fmt.Fprintln(os.Stderr, "  The export driver comes from `idev setup --flow games`.")
	return 2
}

func unityDoctor(opts unityOptions) int {
	app := manager.New()
	status := app.UnityStatusCheck(opts.project)
	if opts.json {
		return printJSON(status)
	}
	fmt.Printf("unity:     %s (project version)\n", status.ProjectVersion)
	fmt.Printf("editor:    %s (%s)\n", status.Editor, state(status.Installed))
	fmt.Printf("iOS build support: %s\n", yesNo(status.IOSSupport))
	if !status.Installed {
		fmt.Println("next:      install Unity externally and set UNITY_EDITOR")
	} else if !status.IOSSupport {
		fmt.Println("next:      add the iOS Build Support module to the editor")
	}
	return 0
}

func yesNo(ok bool) string {
	if ok {
		return "yes"
	}
	return "no"
}
