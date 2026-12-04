package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	helptree "github.com/tekibo/idev/internal/cli/help"
	"github.com/tekibo/idev/internal/manager"
)

// Xtool runs any xtool command with the private environment.
func Xtool(args []string) int {
	return runXtool(args, false)
}

// XtoolMultiPlatform runs xtool from the x86sim pin.
func XtoolMultiPlatform(args []string) int {
	return runXtool(args, true)
}

// DS runs xtool ds.
func DS(args []string) int {
	return runXtool(append([]string{"ds"}, args...), false)
}

// SDK runs xtool sdk, with a parsed status read and the pinned build.
func SDK(args []string) int {
	if len(args) > 0 && args[0] == "build" {
		return SDKBuild(args[1:])
	}
	if len(args) == 2 && args[0] == "status" && wantsHelp(args[1:]) {
		return helptree.Show([]string{"sdk", "status"}, JSON)
	}
	if len(args) == 2 && args[0] == "status" && args[1] == "--json" {
		manager := manager.New()
		status, err := manager.SDKStatus()
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev sdk: %v\n", err)
			return manager.ExitCode(err)
		}
		data, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "idev sdk: %v\n", err)
			return 2
		}
		fmt.Println(string(data))
		return 0
	}
	return runXtool(append([]string{"sdk"}, args...), false)
}

func runXtool(args []string, multi bool) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: idev xtool <args...>")
		return 2
	}
	if len(args) > 0 && args[0] == "auth" && (len(args) < 2 || args[1] != "status") {
		fmt.Fprintln(os.Stderr, "idev xtool: auth is read-only; run xtool auth directly, then idev auth status")
		return 2
	}
	app := manager.New()
	path := app.Xtool.Path
	if !multi && app.Config.MultiPlatformXtoolReady() &&
		app.Config.SDKStamp() == app.Config.MultiPlatform().SDKStamp {
		multi = true
	}
	if multi || multiPlatformTriple(args) {
		if !app.Config.MultiPlatformXtoolReady() {
			fmt.Fprintf(os.Stderr, "idev xtool: multi-platform xtool not installed at %s; run idev setup --multi-platform\n", app.Config.MultiPlatformXtoolBin())
			return 127
		}
		path = app.Config.MultiPlatformXtoolBin()
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "idev: xtool not found; run idev setup")
		return 127
	}
	env := app.Config.SwiftEnv()
	if xtoolSDKCommand(args) {
		env = app.Config.BaseEnv()
	}
	if xtoolBuildCommand(args) {
		env = app.Config.SwiftBuildEnv()
	}
	if err := app.RunCommand(context.Background(), path, args, env, "",
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev xtool: %v\n", err)
		return app.ExitCode(err)
	}
	return 0
}

// xtoolSDKCommand reports the commands that manage the SDK, not consume it.
func xtoolSDKCommand(args []string) bool {
	return len(args) > 0 && args[0] == "sdk"
}

// xtoolBuildCommand reports the commands that need SwiftBuildEnv.
func xtoolBuildCommand(args []string) bool {
	if len(args) < 2 || args[0] != "dev" {
		return false
	}
	switch args[1] {
	case "build", "run", "generate-xcode-project", "build-server":
		return true
	default:
		return false
	}
}
