package xtool

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// Result reports one xtool install.
type Result struct {
	Pin        string
	Root       string
	Link       string
	Source     string
	Already    bool
	Shim       string
	ShimOnPath bool
}

// InstallSource fetches, builds, and links the pinned xtool from source.
func InstallSource(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool, stdout, stderr io.Writer) (Result, error) {
	if cfg.SourcesErr != nil {
		return Result{}, cfg.SourcesErr
	}
	if !config.IsExec(filepath.Join(cfg.SwiftBin(), "swift")) {
		return Result{}, ErrSwiftMissing
	}
	if spec.Archive == "" || spec.SHA256 == "" {
		return Result{}, fmt.Errorf("xtool: source archive is not pinned")
	}
	if !force && config.IsExec(spec.Bin) {
		if err := verify(cfg, runner); err == nil {
			return already(cfg, spec)
		}
		return Result{}, fmt.Errorf("existing xtool is incomplete; run with --force")
	}
	if force {
		rollback(cfg)
	}
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return Result{}, err
	}
	keep := false
	defer func() {
		if !keep {
			rollback(cfg)
		}
	}()
	component := release.Component{Version: spec.Pin, URL: spec.Archive, SHA256: spec.SHA256}
	if _, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, component, spec.Source, cfg.Path("cache", "downloads")); err != nil {
		return Result{}, err
	}
	if err := build(cfg, runner, spec.Source, stdout, stderr); err != nil {
		return Result{}, err
	}
	binDir, err := binPath(cfg, runner, spec.Source)
	if err != nil {
		return Result{}, err
	}
	if err := installutil.CopyFile(filepath.Join(binDir, "xtool"), spec.Bin, 0644); err != nil {
		return Result{}, err
	}
	if err := os.Chmod(spec.Bin, 0755); err != nil {
		return Result{}, err
	}
	if err := copyRuntime(cfg, runner, binDir, spec.Root); err != nil {
		return Result{}, err
	}
	result, err := finish(cfg, runner, spec, true)
	if err != nil {
		return result, err
	}
	keep = true
	return result, nil
}
