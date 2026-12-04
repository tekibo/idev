package repair

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/xtool"
)

func sdkAction(cfg config.Config, runner execx.Runner, oldRoots []string) (Action, error) {
	registration, err := repairRegistration(cfg, oldRoots)
	if err != nil {
		return failed("sdk", err), err
	}
	if !config.IsExec(cfg.XtoolBin()) {
		if registration.Status == "repaired" {
			return registration, nil
		}
		return skip("sdk", "xtool not installed"), nil
	}
	path, statusErr := sdkStatus(cfg, runner)
	if path != "" && config.IsFile(filepath.Join(path, "info.json")) {
		if under(cfg.Home, path) {
			return repaired("sdk", path), nil
		}
		return action("sdk", "stale", path, "registered SDK is outside the private root; use the bind plan"), nil
	}
	if registration.Status == "repaired" {
		return registration, nil
	}
	if statusErr != nil {
		return skip("sdk", "xtool sdk status: "+statusErr.Error()), nil
	}
	if bundle := latestCachedSDK(cfg.SDKCacheRoot()); bundle != "" {
		if err := installCachedSDK(cfg, runner, bundle); err != nil {
			return failed("sdk", err), err
		}
		if path, err := sdkStatus(cfg, runner); err == nil && path != "" {
			return repaired("sdk", path), nil
		}
	}
	return skip("sdk", "not installed; run idev sdk install <Xcode.xip>"), nil
}

func sdkStatus(cfg config.Config, runner execx.Runner) (string, error) {
	client := xtool.NewWithRunner(cfg, runner)
	if !client.Available() {
		return "", xtool.ErrMissing
	}
	output, err := client.Output([]string{"sdk", "status"})
	if err != nil {
		return "", err
	}
	return xtool.ParseSDKPath(string(output)), nil
}
