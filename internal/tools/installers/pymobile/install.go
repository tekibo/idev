package pymobile

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// Result reports one pymobiledevice3 install.
type Result struct {
	Version string
	Root    string
	Bin     string
	Link    string
	Already bool
}

// Install creates the private venv and pins pymobiledevice3.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool, stdout, stderr io.Writer) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	spec := NewSpec(cfg)
	if !force && config.IsExec(spec.Link) && installutil.VersionMatches(runner, spec.Link, []string{"version"}, spec.Version) {
		return Result{Version: spec.Version, Root: spec.Root, Bin: spec.Bin, Link: spec.Link, Already: true}, nil
	}
	if force {
		if err := os.RemoveAll(spec.Root); err != nil {
			return Result{}, err
		}
		_ = os.Remove(spec.Link)
	}
	python := cfg.PythonBin()
	if !config.IsExec(python) {
		return Result{}, fmt.Errorf("%w: %s; run idev setup --python", ErrPythonMissing, python)
	}
	if err := os.MkdirAll(cfg.Path("bin"), 0755); err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(spec.Cache, 0755); err != nil {
		return Result{}, err
	}
	env := config.EnvWith(map[string]string{
		"PIP_CACHE_DIR":    spec.Cache,
		"PYTHONNOUSERSITE": "1",
	})
	if err := runner.Run(execx.Command{
		Name:   python,
		Args:   []string{"-m", "venv", spec.Root},
		Env:    env,
		Stdout: stdout,
		Stderr: stderr,
	}); err != nil {
		return Result{}, err
	}
	venvPython := filepath.Join(spec.Root, "bin", "python")
	if !config.IsExec(venvPython) {
		return Result{}, fmt.Errorf("%w: %s", ErrVenvMissing, venvPython)
	}
	lock, err := requirements(spec.Version)
	if err != nil {
		return Result{}, err
	}
	lockPath := filepath.Join(spec.Root, "requirements.lock")
	if err := os.WriteFile(lockPath, lock, 0644); err != nil {
		return Result{}, err
	}
	if err := runner.Run(execx.Command{
		Name:   venvPython,
		Args:   []string{"-m", "pip", "install", "--require-hashes", "--no-deps", "-r", lockPath},
		Env:    env,
		Stdout: stdout,
		Stderr: stderr,
	}); err != nil {
		return Result{}, err
	}
	_ = os.Remove(spec.Link)
	if err := installutil.RelLink(spec.Link, spec.Bin); err != nil {
		return Result{}, err
	}
	if !installutil.VersionMatches(runner, spec.Link, []string{"version"}, spec.Version) {
		return Result{}, fmt.Errorf("%w: %s", ErrVersionMismatch, spec.Version)
	}
	return Result{Version: spec.Version, Root: spec.Root, Bin: spec.Bin, Link: spec.Link}, nil
}

// RepairLink rewrites the manager link when the venv is installed.
func RepairLink(cfg config.Config) (bool, error) {
	spec := NewSpec(cfg)
	if !config.IsExec(spec.Bin) {
		return false, nil
	}
	return true, installutil.RelLink(spec.Link, spec.Bin)
}
