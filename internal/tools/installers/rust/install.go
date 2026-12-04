package rust

import (
	"context"
	"io"
	"os"
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Result reports one private Rust toolchain install.
type Result struct {
	Version       string   `json:"version"`
	RustupVersion string   `json:"rustup_version"`
	Root          string   `json:"root"`
	Targets       []string `json:"targets"`
	Already       bool     `json:"already"`
}

// Install downloads the pinned rustup-init, installs the minimal toolchain
// with the iOS targets, and writes the private wrappers.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool,
	stdout io.Writer) (Result, error) {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		Version: spec.Version, RustupVersion: spec.RustupVersion,
		Root: spec.Root, Targets: spec.Targets,
	}
	if !force && Verify(cfg, runner) == nil {
		if err := EnsureLinks(cfg); err != nil {
			return Result{}, err
		}
		result.Already = true
		return result, nil
	}
	if force {
		removeToolchain(spec)
	}
	if !force && config.IsExec(spec.Rustup) && rustupVersionMatches(cfg, runner, spec) == nil {
		if err := addTargets(cfg, runner, spec, stdout); err != nil {
			return Result{}, err
		}
		if err := EnsureLinks(cfg); err != nil {
			return Result{}, err
		}
		if err := Verify(cfg, runner); err == nil {
			result.Already = true
			return result, nil
		}
	}
	if err := installInit(ctx, cfg, runner, spec, stdout); err != nil {
		removeToolchain(spec)
		return Result{}, err
	}
	if err := EnsureLinks(cfg); err != nil {
		return Result{}, err
	}
	if err := Verify(cfg, runner); err != nil {
		removeToolchain(spec)
		return Result{}, err
	}
	return result, nil
}

func removeToolchain(spec Spec) {
	_ = os.RemoveAll(spec.RustupHome)
	_ = os.RemoveAll(spec.CargoHome)
	_ = os.Remove(spec.Init)
}
