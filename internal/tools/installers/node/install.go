package node

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

// Result reports one Node install.
type Result struct {
	Version string
	Root    string
	Cache   string
	Already bool
}

// Install downloads, verifies, extracts, and checks the official Node runtime.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool, stdout io.Writer) (Result, error) {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	if !force && config.IsExec(cfg.NodeBin()) {
		if err := Verify(cfg, runner); err == nil {
			return Result{Version: spec.Version, Root: spec.Root, Cache: spec.Cache, Already: true}, nil
		}
		return Result{}, fmt.Errorf("existing Node runtime is incomplete; run with --force")
	}
	if err := os.MkdirAll(spec.Cache, 0755); err != nil {
		return Result{}, err
	}
	if err := download.File(ctx, spec.ShasumsURL, spec.ShasumsSHA256, spec.Shasums, nil); err != nil {
		return Result{}, err
	}
	if err := verifyShasum(spec.Shasums, spec.TarballName, spec.SHA256); err != nil {
		return Result{}, err
	}
	component := release.Component{Version: spec.Version, URL: spec.URL, SHA256: spec.SHA256}
	_, err = release.FetchProgress(ctx, spec.URL, component, spec.Root, spec.Cache, download.Log(stdout, "node"))
	if err != nil {
		return Result{}, err
	}
	if err := Verify(cfg, runner); err != nil {
		_ = os.RemoveAll(spec.Root)
		return Result{}, err
	}
	return Result{Version: spec.Version, Root: spec.Root, Cache: spec.Cache}, nil
}

// Verify runs the private node and npm and checks the pinned version. Node
// links libatomic, which the compat set carries; use the same environment the
// manager uses for Node so the check matches real runs.
func Verify(cfg config.Config, runner execx.Runner) error {
	output, err := runner.Output(execx.Command{
		Name: cfg.NodeBin(),
		Args: []string{"--version"},
		Env:  cfg.BaseEnv(),
	})
	if err != nil || !strings.Contains(string(output), cfg.NodeVersion()) {
		return fmt.Errorf("node --version does not match %s at %s", cfg.NodeVersion(), cfg.NodeBin())
	}
	if !config.IsExec(cfg.NodeNpm()) {
		return fmt.Errorf("npm missing at %s", cfg.NodeNpm())
	}
	return nil
}
