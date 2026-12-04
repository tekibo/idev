package cocoapods

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Result reports one CocoaPods install.
type Result struct {
	Version     string
	RubyVersion string
	Root        string
	Bin         string
	Link        string
	Already     bool
}

// Install creates the portable Ruby, the pinned gem tree, the Linux hooks and
// shims, and the pod wrapper. No system Ruby, gem or Bundler is used.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool, stdout, stderr io.Writer) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	spec := NewSpec(cfg)
	if err := spec.validateRuby(); err != nil {
		return Result{}, err
	}
	if !force && installed(spec, runner) {
		if err := refreshLayer(spec); err != nil {
			return Result{}, err
		}
		return Result{Version: spec.Version, RubyVersion: spec.RubyVersion, Root: spec.Root, Bin: spec.Bin, Link: spec.Link, Already: true}, nil
	}
	if force {
		if err := os.RemoveAll(spec.Root); err != nil {
			return Result{}, err
		}
		_ = os.Remove(spec.Link)
	}
	if spec.UseHost {
		if err := installHostRuby(spec); err != nil {
			return Result{}, err
		}
	} else if err := installRuby(ctx, cfg, runner, spec, force, stdout); err != nil {
		return Result{}, err
	}
	if err := installGems(ctx, cfg, runner, spec, stdout, stderr); err != nil {
		return Result{}, err
	}
	if err := refreshLayer(spec); err != nil {
		return Result{}, err
	}
	if err := writeStamp(spec); err != nil {
		return Result{}, err
	}
	version, err := podVersion(runner, spec)
	if err != nil || !strings.Contains(version, spec.Version) {
		return Result{}, fmt.Errorf("%w: expected %s, got %q: %v", ErrVersionMismatch, spec.Version, version, err)
	}
	return Result{Version: spec.Version, RubyVersion: spec.RubyVersion, Root: spec.Root, Bin: spec.Bin, Link: spec.Link}, nil
}

func installed(spec Spec, runner execx.Runner) bool {
	if !config.IsExec(spec.Link) || !config.IsExec(spec.Bin) || !stampCurrent(spec) {
		return false
	}
	version, err := podVersion(runner, spec)
	return err == nil && strings.Contains(version, spec.Version)
}

func refreshLayer(spec Spec) error {
	if err := writeAssets(spec); err != nil {
		return err
	}
	return writeWrapper(spec.Link)
}

func podVersion(runner execx.Runner, spec Spec) (string, error) {
	var output bytes.Buffer
	err := runner.Run(execx.Command{
		Name:   spec.Link,
		Args:   []string{"--version"},
		Stdout: &output,
		Stderr: &output,
	})
	return strings.TrimSpace(output.String()), err
}
