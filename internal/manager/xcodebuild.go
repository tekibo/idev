package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	proj "github.com/tekibo/idev/internal/platform/project"
)

// XcodeBuildCommand runs the generic xcode-arm xcodebuild, refusing RN and
// Expo projects before any build starts.
func (a *App) XcodeBuildCommand(args []string) (UpstreamCommand, error) {
	if info, ok := proj.DetectNodeAncestor(xcodebuildDir(args, a.Config.Project)); ok {
		switch info.Kind {
		case proj.ReactNative:
			return UpstreamCommand{}, fmt.Errorf(
				"React Native project at %s: use idev rn (build-ios/run-ios); the generic xcodebuild path is the xcode arm only",
				info.Dir)
		case proj.Expo:
			return UpstreamCommand{}, fmt.Errorf(
				"Expo project at %s: use idev expo (run:ios); the generic xcodebuild path is the xcode arm only",
				info.Dir)
		}
	}
	binary := a.Config.Path("xcode", "bin", "xcodebuild")
	if !config.IsExec(binary) {
		return UpstreamCommand{}, fmt.Errorf("xcode arm not installed at %s; run idev setup --xcode", binary)
	}
	return UpstreamCommand{Name: binary, Args: args}, nil
}

func xcodebuildDir(args []string, fallback string) string {
	cwd, _ := os.Getwd()
	container := ""
	for index, arg := range args {
		switch {
		case arg == "-project" || arg == "-workspace":
			if index+1 < len(args) {
				container = args[index+1]
			}
		case strings.HasPrefix(arg, "-project="):
			container = strings.TrimPrefix(arg, "-project=")
		case strings.HasPrefix(arg, "-workspace="):
			container = strings.TrimPrefix(arg, "-workspace=")
		}
	}
	if container == "" {
		return fallback
	}
	if !filepath.IsAbs(container) {
		container = filepath.Join(cwd, container)
	}
	return filepath.Dir(container)
}
