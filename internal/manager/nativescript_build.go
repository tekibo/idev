package manager

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// NativescriptBuildOptions selects one NativeScript iOS build.
type NativescriptBuildOptions struct {
	Project       string   `json:"project"`
	Configuration string   `json:"configuration"`
	Scheme        string   `json:"scheme,omitempty"`
	Device        bool     `json:"device"`
	Extra         []string `json:"extra,omitempty"`
}

// NativescriptBuildCommands returns prepare followed by the xcode-arm build.
func (a *App) NativescriptBuildCommands(opts NativescriptBuildOptions) ([]UpstreamCommand, error) {
	dir := opts.Project
	if dir == "" {
		dir = a.Config.Project
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if info, err := os.Stat(filepath.Join(dir, "package.json")); err != nil || info.IsDir() {
		return nil, fmt.Errorf("no NativeScript app in %s (package.json missing)", dir)
	}
	if opts.Configuration == "" {
		opts.Configuration = "Debug"
	}
	prepare, err := a.NativescriptPrepareCommand(dir)
	if err != nil {
		return nil, err
	}
	if !config.IsExec(a.Config.XcodeBuildBin()) {
		return nil, fmt.Errorf("the generic Xcode arm is missing at %s; run idev setup --xcode", a.Config.XcodeBuildBin())
	}
	project, scheme, err := NativescriptPreparedProject(dir)
	if err != nil {
		// The build command is added after prepare writes platforms/ios.
		return []UpstreamCommand{prepare}, nil
	}
	if opts.Scheme != "" {
		scheme = opts.Scheme
	}
	args := []string{
		"-project", project, "-scheme", scheme, "-configuration", opts.Configuration,
		"-derivedDataPath", a.Config.NativescriptDerivedData(),
	}
	if opts.Device {
		args = append(args, "-sdk", "iphoneos", "-destination", "generic/platform=iOS")
	} else {
		args = append(args, "-sdk", "iphonesimulator", "-destination", "generic/platform=iOS Simulator")
	}
	args = append(args, opts.Extra...)
	args = append(args, "build")
	build := UpstreamCommand{Name: a.Config.XcodeBuildBin(), Args: args, Env: a.Config.XcodeEnv()}
	return []UpstreamCommand{prepare, build}, nil
}
