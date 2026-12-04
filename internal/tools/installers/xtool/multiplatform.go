package xtool

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// MultiPlatformSpec is the separate x86sim xtool source build plan.
type MultiPlatformSpec struct {
	Pin     string
	Repo    string
	Archive string
	SHA256  string
	Root    string
	Bin     string
	Source  string
}

// NewMultiPlatformSpec returns the multi-platform xtool paths.
func NewMultiPlatformSpec(cfg config.Config) MultiPlatformSpec {
	mp := cfg.MultiPlatform()
	return MultiPlatformSpec{
		Pin: mp.XtoolSHA, Repo: mp.XtoolRepo, Archive: mp.XtoolURL,
		SHA256: mp.XtoolSHA256, Root: cfg.MultiPlatformXtoolRoot(),
		Bin: cfg.MultiPlatformXtoolBin(), Source: cfg.MultiPlatformXtoolSource(),
	}
}

// InstallMultiPlatform builds the x86sim xtool without touching the base pin.
func InstallMultiPlatform(ctx context.Context, cfg config.Config, runner execx.Runner, force bool, stdout, stderr io.Writer) (Result, error) {
	spec := NewMultiPlatformSpec(cfg)
	if !config.IsExec(filepath.Join(cfg.SwiftBin(), "swift")) {
		return Result{}, ErrSwiftMissing
	}
	if spec.Archive == "" || spec.SHA256 == "" {
		return Result{}, fmt.Errorf("xtool: multi-platform source archive is not pinned")
	}
	if !force && config.IsExec(spec.Bin) {
		if err := verifyMultiPlatform(cfg, runner, spec); err == nil {
			return Result{Pin: spec.Pin, Root: spec.Root, Source: spec.Source, Already: true}, nil
		}
		return Result{}, fmt.Errorf("existing multi-platform xtool is incomplete; run idev setup --multi-platform --force")
	}
	if force {
		_ = os.RemoveAll(spec.Root)
	}
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return Result{}, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(spec.Root)
		}
	}()
	component := release.Component{Version: spec.Pin, URL: spec.Archive, SHA256: spec.SHA256}
	if _, err := release.Fetch(ctx, spec.Archive, component, spec.Source, cfg.Path("cache", "downloads")); err != nil {
		return Result{}, err
	}
	env := multiPlatformBuildEnv(cfg)
	if err := buildWithEnv(cfg, runner, spec.Source, env, stdout, stderr); err != nil {
		return Result{}, err
	}
	binDir, err := binPathWithEnv(cfg, runner, spec.Source, env)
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
	if err := verifyMultiPlatform(cfg, runner, spec); err != nil {
		return Result{}, err
	}
	_ = os.RemoveAll(spec.Source)
	keep = true
	return Result{Pin: spec.Pin, Root: spec.Root, Source: spec.Source}, nil
}

func multiPlatformBuildEnv(cfg config.Config) []string {
	return cfg.SwiftEnvWith(map[string]string{"XTOOL_VERSION": cfg.MultiPlatform().XtoolSHA})
}

func verifyMultiPlatform(cfg config.Config, runner execx.Runner, spec MultiPlatformSpec) error {
	base := Spec{Root: spec.Root, Bin: spec.Bin}
	output, err := runner.Output(execx.Command{Name: spec.Bin, Args: []string{"--version"}, Env: prebuiltEnv(cfg, base)})
	if err != nil {
		return fmt.Errorf("multi-platform xtool --version: %w", err)
	}
	if !strings.Contains(string(output), spec.Pin) {
		return fmt.Errorf("%w: %s", ErrPinMismatch, strings.TrimSpace(string(output)))
	}
	return nil
}
