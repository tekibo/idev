package manager

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/nativescript"
)

// NativescriptPlan is the NativeScript arm install plan.
type NativescriptPlan struct {
	Payload   string `json:"payload"`
	Version   string `json:"version"`
	Root      string `json:"root"`
	Generator string `json:"generator"`
	Node      string `json:"node"`
	Python    string `json:"python"`
	Pod       string `json:"pod"`
	Xcode     string `json:"xcode"`
	Commit    string `json:"commit"`
	Repo      string `json:"repo"`
}

// NativescriptResult reports one arm install.
type NativescriptResult struct {
	Payload string `json:"payload"`
	Root    string `json:"root"`
	Written int    `json:"written"`
	Already bool   `json:"already"`
}

// NativescriptSetupPlan describes the installed and required paths.
func (a *App) NativescriptSetupPlan() NativescriptPlan {
	pin := a.Config.Lock.Idev.Nativescript
	return NativescriptPlan{
		Payload:   a.Config.NativescriptRoot(),
		Version:   a.Config.NativescriptPayloadVersion(),
		Root:      a.Config.NativescriptRoot(),
		Generator: a.Config.NativescriptGenerator(),
		Node:      a.Config.NodeBin(),
		Python:    a.Config.PythonBin(),
		Pod:       a.Config.PodLink(),
		Xcode:     a.Config.XcodeBuildBin(),
		Commit:    pin.Commit,
		Repo:      pin.Repo,
	}
}

// InstallNativescript installs the NativeScript payload from the release.
func (a *App) InstallNativescript(ctx context.Context, stdout io.Writer) (NativescriptResult, error) {
	result := NativescriptResult{Root: a.Config.NativescriptRoot()}
	setup, err := a.SetupPayloads(ctx, []string{"nativescript"}, stdout)
	if err != nil {
		return result, err
	}
	result.Payload = a.Config.NativescriptRoot()
	result.Written = setup.Written
	result.Already = setup.Written == 0 && config.IsExec(a.Config.NativescriptScript("prepare.sh"))
	return result, nil
}

// NativescriptPrepareCommand returns the prepare command for one app.
func (a *App) NativescriptPrepareCommand(dir string) (UpstreamCommand, error) {
	client := nativescript.New(a.Config, a.Runner)
	args := []string{}
	if dir != "" {
		args = append(args, dir)
	}
	command, err := client.Command("prepare.sh", args)
	if err != nil {
		return UpstreamCommand{}, err
	}
	return UpstreamCommand{Name: command.Name, Args: command.Args, Env: command.Env}, nil
}

// NativescriptGeneratorCommand returns the metadata-generator build command.
func (a *App) NativescriptGeneratorCommand() (UpstreamCommand, error) {
	client := nativescript.New(a.Config, a.Runner)
	command, err := client.Command("build-metadata-generator.sh", nil)
	if err != nil {
		return UpstreamCommand{}, err
	}
	return UpstreamCommand{Name: command.Name, Args: command.Args, Env: command.Env}, nil
}

// NativescriptPreview returns a command preview for a payload script.
func (a *App) NativescriptPreview(script string, args []string) string {
	return nativescript.New(a.Config, a.Runner).Preview(script, args)
}

// NativescriptPreparedProject returns the generated iOS project and scheme.
func NativescriptPreparedProject(dir string) (string, string, error) {
	iosDir := filepath.Join(dir, "platforms", "ios")
	matches, _ := filepath.Glob(filepath.Join(iosDir, "*.xcodeproj"))
	if len(matches) == 0 {
		return "", "", fmt.Errorf("no platforms/ios/*.xcodeproj in %s; run idev nativescript prepare", dir)
	}
	project := matches[0]
	scheme := strings.TrimSuffix(filepath.Base(project), ".xcodeproj")
	if shared, _ := filepath.Glob(filepath.Join(project, "xcshareddata", "xcschemes", "*.xcscheme")); len(shared) > 0 {
		scheme = strings.TrimSuffix(filepath.Base(shared[0]), ".xcscheme")
	}
	return project, scheme, nil
}
