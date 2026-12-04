package python

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

// Result reports one portable Python install.
type Result struct {
	Version string
	Root    string
	Bin     string
	Link    string
	Already bool
}

// Install downloads, verifies, extracts, and links the portable Python.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool,
	stdout io.Writer) (Result, error) {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	if !force && config.IsExec(spec.Bin) {
		if err := ensureLinks(spec); err != nil {
			return Result{}, err
		}
		if versionMatches(runner, spec) {
			return Result{Version: spec.Version, Root: spec.Root, Bin: spec.Bin, Link: spec.Link, Already: true}, nil
		}
		return Result{}, fmt.Errorf("%w: run with --force", ErrVersionMismatch)
	}
	if force {
		_ = os.RemoveAll(spec.Root)
		_ = os.Remove(spec.Link)
		_ = os.Remove(spec.Alias)
	}
	component := release.Component{Version: spec.Version, URL: spec.URL, SHA256: spec.SHA256}
	_, err = release.FetchProgress(ctx, "", component, spec.Root, spec.Cache, download.Log(stdout, "python"))
	if err != nil {
		return Result{}, err
	}
	if !config.IsExec(spec.Bin) {
		_ = os.RemoveAll(spec.Root)
		return Result{}, fmt.Errorf("%w: %s", ErrInterpreterMissing, spec.Bin)
	}
	if err := ensureLinks(spec); err != nil {
		return Result{}, err
	}
	if !versionMatches(runner, spec) {
		return Result{}, fmt.Errorf("%w: %s", ErrVersionMismatch, spec.Version)
	}
	return Result{Version: spec.Version, Root: spec.Root, Bin: spec.Bin, Link: spec.Link}, nil
}

func ensureLinks(spec Spec) error {
	if err := os.MkdirAll(filepath.Dir(spec.Link), 0755); err != nil {
		return err
	}
	for _, link := range []string{spec.Link, spec.Alias} {
		_ = os.Remove(link)
		if err := os.Symlink(spec.Bin, link); err != nil {
			return err
		}
	}
	return nil
}

func versionMatches(runner execx.Runner, spec Spec) bool {
	output, err := runner.Output(execx.Command{Name: spec.Bin, Args: []string{"--version"}})
	return err == nil && strings.Contains(string(output), spec.Version)
}
