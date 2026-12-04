package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/manager"
)

func godotBuild(command string, opts godotOptions) int {
	app := manager.New()
	plan, err := app.GodotExportPlanFor(opts.project, opts.out, opts.preset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "idev godot: %v\n", err)
		return 2
	}
	if opts.dryRun {
		fmt.Println(plan.Script, plan.Args)
		if command == "build" {
			fmt.Println("idev xcodebuild -project <OUT>/*.xcodeproj -scheme <name> -configuration Debug -destination generic/platform=iOS CODE_SIGNING_ALLOWED=NO build")
		}
		return 0
	}
	if opts.json {
		return printJSON(map[string]any{"script": plan.Script, "args": plan.Args, "project": plan.Project, "out": plan.Out, "preset": plan.Preset})
	}
	if err := app.RunCommand(context.Background(), plan.Script, plan.Args, plan.Env, plan.Project,
		os.Stdin, os.Stdout, os.Stderr, JSON); err != nil {
		fmt.Fprintf(os.Stderr, "idev godot: %v\n", err)
		return app.ExitCode(err)
	}
	if command == "export" {
		return 0
	}
	buildArgs := godotXcodeArgs(plan.Out, opts.release)
	if buildArgs[1] == "" {
		fmt.Fprintf(os.Stderr, "idev godot: the export wrote no Xcode project in %s\n", plan.Out)
		return 1
	}
	return XcodeBuild(buildArgs)
}

func godotXcodeArgs(out string, release bool) []string {
	project := ""
	matches, _ := filepath.Glob(filepath.Join(out, "*.xcodeproj"))
	if len(matches) > 0 {
		project = matches[0]
	}
	scheme := ""
	if project != "" {
		scheme = filepath.Base(project)
		scheme = scheme[:len(scheme)-len(".xcodeproj")]
	}
	config := "Debug"
	if release {
		config = "Release"
	}
	return []string{"-project", project, "-scheme", scheme, "-configuration", config,
		"-destination", "generic/platform=iOS", "-derivedDataPath", filepath.Join(out, "build", "xcodebuild"),
		"CODE_SIGNING_ALLOWED=NO", "build"}
}
