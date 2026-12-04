package xtool

import (
	"os"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

func already(cfg config.Config, spec Spec) (Result, error) {
	shim, onPath, err := writeShim(cfg)
	if err != nil {
		return Result{}, err
	}
	_ = os.RemoveAll(spec.Source)
	return Result{Pin: spec.Pin, Root: spec.Root, Link: spec.Link, Source: spec.Source,
		Already: true, Shim: shim, ShimOnPath: onPath}, nil
}

func finish(cfg config.Config, runner execx.Runner, spec Spec, built bool) (Result, error) {
	env := cfg.SwiftEnv()
	if !built {
		env = prebuiltEnv(cfg, spec)
	}
	if err := os.MkdirAll(cfg.Path("bin"), 0755); err != nil {
		return Result{}, err
	}
	if err := installutil.RelLink(spec.Link, spec.Bin); err != nil {
		return Result{}, err
	}
	if err := verifyEnv(cfg, runner, env); err != nil {
		return Result{}, err
	}
	shim, onPath, err := writeShim(cfg)
	if err != nil {
		return Result{}, err
	}
	_ = os.RemoveAll(spec.Source)
	return Result{Pin: spec.Pin, Root: spec.Root, Link: spec.Link, Source: spec.Source,
		Shim: shim, ShimOnPath: onPath}, nil
}
