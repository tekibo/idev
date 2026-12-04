package manager

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
)

// XcodeBuildCommand returns the generic xcodebuild arm command.
func (a *App) XcodeBuildCommand(args []string) (UpstreamCommand, error) {
	if kind, owned := a.XcodeNodeOwned(args); owned {
		return UpstreamCommand{}, fmt.Errorf("%s belongs to the RN arm; use idev rn or idev expo", kind)
	}
	if !config.IsExec(a.Config.XcodeBuildBin()) {
		return UpstreamCommand{}, fmt.Errorf("the generic Xcode arm is missing at %s; run idev setup --xcode", a.Config.XcodeBuildBin())
	}
	return UpstreamCommand{Name: a.Config.XcodeBuildBin(), Args: args, Env: a.Config.XcodeEnv()}, nil
}

// XcbuildCommand returns the arm's older ninja builder.
func (a *App) XcbuildCommand(args []string) (UpstreamCommand, error) {
	if kind, owned := a.XcodeNodeOwned(args); owned {
		return UpstreamCommand{}, fmt.Errorf("%s belongs to the RN arm; use idev rn or idev expo", kind)
	}
	if !config.IsExec(a.Config.XcodeXcbuildBin()) {
		return UpstreamCommand{}, fmt.Errorf("the generic Xcode arm is missing at %s; run idev setup --xcode", a.Config.XcodeXcbuildBin())
	}
	return UpstreamCommand{Name: a.Config.XcodeXcbuildBin(), Args: args, Env: a.Config.XcodeEnv()}, nil
}

// XcodeNodeOwned reports an RN or Expo project in the working directory, an
// explicit -project/-workspace, or their parents.
func (a *App) XcodeNodeOwned(args []string) (string, bool) {
	dirs := []string{a.Config.Project}
	for index := 0; index+1 < len(args); index++ {
		if args[index] != "-project" && args[index] != "-workspace" {
			continue
		}
		if abs, err := filepath.Abs(args[index+1]); err == nil {
			dirs = append(dirs, filepath.Dir(abs))
		}
	}
	for _, dir := range dirs {
		for depth := 0; depth < 3 && dir != ""; depth++ {
			info := project.Detect(dir)
			if info.Kind == project.Expo || info.Kind == project.ReactNative {
				return string(info.Kind), true
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", false
}
