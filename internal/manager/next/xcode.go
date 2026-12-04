package next

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
)

func xcodeStep(cfg config.Config, info project.Info) Step {
	if info.Kind != project.Xcode && info.Kind != project.NativeScript && !info.Kind.Shell() {
		return Step{ID: "xcode", Label: "Xcode arm", Done: true}
	}
	if info.Kind.Shell() && info.NativeDir == "" {
		return Step{
			ID: "xcode", Label: "Shell iOS project",
			Detail:  "the shell has not generated its iOS project yet",
			Command: shellAddCommand(info.Kind),
		}
	}
	if !config.IsExec(cfg.XcodeBuildBin()) {
		return Step{
			ID: "xcode", Label: "Xcode arm",
			Detail: "the generic Xcode arm is not installed", Command: "idev setup --xcode",
		}
	}
	if !config.IsFile(filepath.Join(cfg.XcodeSDKView(), "info.json")) {
		return Step{
			ID: "xcode", Label: "Xcode arm",
			Detail: "the arm SDK view is missing at " + cfg.XcodeSDKView(), Command: "idev setup --xcode",
		}
	}
	return Step{ID: "xcode", Label: "Xcode arm", Done: true}
}

func shellAddCommand(kind project.Kind) string {
	if kind == project.Cordova {
		return "idev cordova add"
	}
	return "idev capacitor add"
}
