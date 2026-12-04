package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

// Ship runs the project's delivery path. React Native projects are routed to
// the protected RN arm; every other project uses the xtool ship script.
func Ship(args []string) int {
	if wantsHelp(args) {
		fmt.Println("Usage: idev ship [--upload] [--xcarchive [PATH]] | [--device [TEAMID]] | [--simulator] [--xcode-version V] [--xcode-build B]")
		fmt.Println("React Native: idev ship [--xcarchive [PATH]] [--simulator] routes through idev rn.")
		return 0
	}
	app := manager.New()
	if app.IsReactNative() {
		return shipReactNative(args)
	}
	script := []string{}
	env := map[string]string{}
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--xcode-version":
			index++
			if index >= len(args) {
				fmt.Fprintln(os.Stderr, "idev ship: --xcode-version needs a value")
				return 2
			}
			env["XCODE_VERSION"] = args[index]
		case "--xcode-build":
			index++
			if index >= len(args) {
				fmt.Fprintln(os.Stderr, "idev ship: --xcode-build needs a value")
				return 2
			}
			env["XCODE_BUILD"] = args[index]
		default:
			script = append(script, args[index])
		}
	}
	command, err := app.ShipCommand(script, env)
	return runUpstream("ship", app, command, err)
}

func shipReactNative(args []string) int {
	rnArgs := []string{"build-ios"}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--xcarchive":
			rnArgs = append(rnArgs, arg)
			if index+1 < len(args) && !strings.HasPrefix(args[index+1], "-") {
				rnArgs = append(rnArgs, args[index+1])
				index++
			}
		case strings.HasPrefix(arg, "--xcarchive="), arg == "--simulator":
			rnArgs = append(rnArgs, arg)
		case arg == "--upload", arg == "--device", strings.HasPrefix(arg, "--device="),
			arg == "--xcode-version", arg == "--xcode-build":
			fmt.Fprintf(os.Stderr,
				"idev ship: %s is not supported for React Native; use idev rn (build-ios/run-ios)\n", arg)
			return 2
		default:
			fmt.Fprintf(os.Stderr,
				"idev ship: unknown React Native delivery option %q; use --xcarchive or --simulator\n", arg)
			return 2
		}
	}
	return ReactNative(rnArgs)
}
