package xcode

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

func installSweetpad(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool, stdout io.Writer) (bool, error) {
	if !force && config.IsExec(spec.Sweetpad) && verifySweetpad(runner, cfg, spec) == nil {
		if err := linkSweetpad(spec); err != nil {
			return false, err
		}
		return false, nil
	}
	if spec.SweetpadArchive.URL == "" || spec.SweetpadArchive.SHA256 == "" {
		return false, fmt.Errorf("sweetpad: the sources.lock pin is empty")
	}
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return false, err
	}
	archive := cfg.Path("cache", "downloads", filepath.Base(spec.SweetpadArchive.URL))
	if err := download.File(ctx, spec.SweetpadArchive.URL, spec.SweetpadArchive.SHA256, archive, nil); err != nil {
		return false, fmt.Errorf("sweetpad: %w", err)
	}
	if stdout != nil {
		fmt.Fprintf(stdout, "sweetpad: %s (linux)\n", spec.SweetpadPin)
	}
	temp, err := os.MkdirTemp(spec.Root, ".sweetpad-")
	if err != nil {
		return false, err
	}
	defer func() { _ = os.RemoveAll(temp) }()
	if _, err := release.ExtractArchive(archive, temp); err != nil {
		return false, err
	}
	if info, err := os.Stat(filepath.Join(temp, "sweetpad")); err != nil || info.IsDir() {
		return false, ErrSweetpadVersion
	}
	if err := os.Chmod(filepath.Join(temp, "sweetpad"), 0755); err != nil {
		return false, err
	}
	_ = os.RemoveAll(spec.SweetpadRoot)
	_ = os.Remove(filepath.Join(spec.Root, "current"))
	if err := os.Rename(temp, spec.SweetpadRoot); err != nil {
		return false, err
	}
	if err := linkSweetpad(spec); err != nil {
		return false, err
	}
	if err := verifySweetpad(runner, cfg, spec); err != nil {
		return false, err
	}
	_ = runner.Run(execx.Command{Name: spec.Sweetpad, Args: []string{"feedback", "off"}, Env: cfg.XcodeEnv()})
	return true, nil
}
