package manager

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/xcodetools"
)

// XcodeToolsPlan is the Carthage/XcodeGen/Tuist install plan.
type XcodeToolsPlan = xcodetools.Spec

// XcodeToolsInstall is one xcode-tools install result.
type XcodeToolsInstall = xcodetools.Result

// XcodeToolsPlanFor returns the pinned xcode-tools plan.
func (a *App) XcodeToolsPlanFor() (XcodeToolsPlan, error) {
	return a.ComponentsService.XcodeToolsPlan()
}

// InstallXcodeTools builds Carthage, XcodeGen and Tuist.
func (a *App) InstallXcodeTools(ctx context.Context, force bool, stdout, stderr io.Writer) (XcodeToolsInstall, error) {
	return a.ComponentsService.InstallXcodeTools(ctx, force, stdout, stderr)
}

// XcodeToolCommand returns one xcode-tools wrapper command.
func (a *App) XcodeToolCommand(name string, args []string) (UpstreamCommand, error) {
	path := a.Config.Path("xcode-tools", "bin", name)
	if !config.IsExec(path) {
		return UpstreamCommand{}, fmt.Errorf("%s is missing at %s; run idev setup --xcode-tools", name, path)
	}
	return UpstreamCommand{Name: path, Args: args, Env: a.Config.XcodeToolsEnv()}, nil
}
