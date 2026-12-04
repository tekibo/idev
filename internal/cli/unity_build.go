package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/manager"
)

func unityBuild(command string, opts unityOptions) int {
	app := manager.New()
	plan, err := app.UnityExportPlanFor(opts.project, opts.out, opts.device)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev unity: %v\n", err)
		return 2
	}
	if opts.dryRun {
		fmt.Println(plan.Script, plan.Args)
		if command == "build" {
			fmt.Println("idev xcodebuild -project <OUT>/Unity-iPhone.xcodeproj -scheme Unity-iPhone -destination generic/platform=iOS Simulator CODE_SIGNING_ALLOWED=NO build")
		}
		return 0
	}
	if opts.json {
		return printJSON(map[string]any{"script": plan.Script, "args": plan.Args, "project": plan.Project, "out": plan.Out, "device": plan.Device})
	}
	if err := app.RunCommand(context.Background(), plan.Script, plan.Args, plan.Env, plan.Project,
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev unity: %v\n", err)
		return app.ExitCode(err)
	}
	if command == "export" {
		return 0
	}
	return XcodeBuild(unityXcodeArgs(plan.Out, opts.device))
}

func unityXcodeArgs(out string, device bool) []string {
	destination := "generic/platform=iOS Simulator"
	if device {
		destination = "generic/platform=iOS"
	}
	return []string{"-project", filepath.Join(out, "Unity-iPhone.xcodeproj"), "-scheme", "Unity-iPhone",
		"-configuration", "Debug", "-destination", destination,
		"-derivedDataPath", filepath.Join(out, "build", "xcodebuild"), "CODE_SIGNING_ALLOWED=NO", "build"}
}
