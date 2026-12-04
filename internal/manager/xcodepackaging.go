package manager

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

const xcodeArmHint = "run idev setup --xcode"

// XcframeworkCommand returns the arm's xcframework packager. The
// -create-xcframework action is implied, as idev owns the command name.
func (a *App) XcframeworkCommand(args []string) (UpstreamCommand, error) {
	if !config.IsExec(a.Config.XcodeBuildBin()) {
		return UpstreamCommand{}, fmt.Errorf("the generic Xcode arm is missing at %s; %s", a.Config.XcodeBuildBin(), xcodeArmHint)
	}
	if !hasXcodeArg(args, "-create-xcframework") {
		args = append([]string{"-create-xcframework"}, args...)
	}
	return UpstreamCommand{Name: a.Config.XcodeBuildBin(), Args: args, Env: a.Config.XcodeEnv()}, nil
}

// XcodeArchiveCommand builds an archive through the arm. It accepts the
// xcarchive-style -o/--output and --scheme spellings and defaults the archive
// to build/<scheme>.xcarchive so a project directory needs no flags.
func (a *App) XcodeArchiveCommand(args []string) (UpstreamCommand, error) {
	if kind, owned := a.XcodeNodeOwned(args); owned {
		return UpstreamCommand{}, fmt.Errorf("%s belongs to the RN arm; use idev rn or idev expo", kind)
	}
	if !config.IsExec(a.Config.XcodeBuildBin()) {
		return UpstreamCommand{}, fmt.Errorf("the generic Xcode arm is missing at %s; %s", a.Config.XcodeBuildBin(), xcodeArmHint)
	}
	out := make([]string, 0, len(args)+3)
	scheme, archivePath := "", ""
	export, action := false, false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch arg {
		case "-o", "--output":
			if index+1 >= len(args) {
				return UpstreamCommand{}, fmt.Errorf("%s needs a path", arg)
			}
			archivePath = args[index+1]
			out = append(out, "-archivePath", archivePath)
			index++
		case "--scheme":
			if index+1 >= len(args) {
				return UpstreamCommand{}, fmt.Errorf("--scheme needs a name")
			}
			scheme = args[index+1]
			out = append(out, "-scheme", scheme)
			index++
		case "-scheme":
			if index+1 < len(args) {
				scheme = args[index+1]
			}
			out = append(out, arg)
		case "-archivePath":
			if index+1 < len(args) {
				archivePath = args[index+1]
			}
			out = append(out, arg)
		default:
			out = append(out, arg)
		}
		if arg == "-exportArchive" {
			export = true
		}
		if isXcodeAction(arg) {
			action = true
		}
	}
	if !export && !action {
		out = append(out, "archive")
	}
	if !export && archivePath == "" {
		if scheme == "" {
			scheme = xcodeContainerName(args)
		}
		if scheme == "" {
			scheme = "archive"
		}
		archivePath = filepath.Join(a.Config.Project, "build", scheme+".xcarchive")
		out = append(out, "-archivePath", archivePath)
	}
	return UpstreamCommand{Name: a.Config.XcodeBuildBin(), Args: out, Env: a.Config.XcodeEnv()}, nil
}
