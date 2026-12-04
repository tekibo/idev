package xtool

import (
	"context"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

// InstallPrebuilt unpacks the release's prebuilt xtool archive.
func InstallPrebuilt(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool) (Result, error) {
	if spec.Blocked != "" {
		return Result{}, fmt.Errorf("%w: %s", ErrPrebuiltMissing, spec.Blocked)
	}
	if spec.Archive == "" || spec.SHA256 == "" {
		return Result{}, fmt.Errorf("%w: no artifact URL or SHA-256", ErrPrebuiltMissing)
	}
	if !force && config.IsExec(spec.Bin) {
		if err := verifyEnv(cfg, runner, prebuiltEnv(cfg, spec)); err == nil {
			return already(cfg, spec)
		}
		return Result{}, fmt.Errorf("existing xtool is incomplete; run with --force")
	}
	if force {
		rollback(cfg)
	}
	keep := false
	defer func() {
		if !keep {
			rollback(cfg)
		}
	}()
	component := release.Component{Version: spec.Pin, URL: spec.Archive, SHA256: spec.SHA256}
	if _, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, component, spec.Root, cfg.Path("cache", "downloads")); err != nil {
		return Result{}, err
	}
	if !config.IsFile(spec.Bin) {
		return Result{}, fmt.Errorf("%w: archive has no xtool at %s", ErrPrebuiltMissing, spec.Bin)
	}
	if err := os.Chmod(spec.Bin, 0755); err != nil {
		return Result{}, err
	}
	if result, err := finish(cfg, runner, spec, false); err != nil {
		return result, err
	} else {
		keep = true
		return result, nil
	}
}
