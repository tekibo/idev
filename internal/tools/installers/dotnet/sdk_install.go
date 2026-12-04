package dotnet

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
)

// installSDK downloads and extracts the pinned SDK when it is absent.
func installSDK(ctx context.Context, cfg config.Config, spec Spec, runner execx.Runner,
	force bool, stdout io.Writer) error {
	if force {
		if err := os.RemoveAll(spec.SDKRoot); err != nil {
			return err
		}
	}
	if config.IsExec(spec.Bin) {
		return verifySDKVersion(cfg, spec, runner)
	}
	if _, err := os.Stat(spec.SDKRoot); err == nil {
		return fmt.Errorf("private .NET SDK is incomplete at %s; run with --force", spec.SDKRoot)
	}
	archive := filepath.Join(spec.Cache, spec.Tarball)
	fmt.Fprintf(stdout, "dotnet: SDK %s into %s\n", spec.Version, spec.SDKRoot)
	if err := download.File(ctx, spec.URL, spec.SHA256, archive, download.Log(stdout, "dotnet")); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(spec.SDKRoot), 0755); err != nil {
		return err
	}
	temporary, err := os.MkdirTemp(filepath.Dir(spec.SDKRoot), ".dotnet-sdk-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(temporary) }()
	if err := extractSDK(archive, temporary); err != nil {
		return err
	}
	if err := os.Rename(temporary, spec.SDKRoot); err != nil {
		return err
	}
	return verifySDKVersion(cfg, spec, runner)
}

func verifySDKVersion(cfg config.Config, spec Spec, runner execx.Runner) error {
	output, err := runner.Output(execx.Command{
		Name: spec.Bin,
		Args: []string{"--version"},
		Env:  cfg.DotnetEnv(),
	})
	if err != nil {
		return fmt.Errorf("run %s --version: %w", spec.Bin, err)
	}
	if got := string(output); got != spec.Version+"\n" && got != spec.Version {
		return fmt.Errorf("%s --version is %q; pinned %s", spec.Bin, got, spec.Version)
	}
	return nil
}

func linkDotnet(cfg config.Config, source string) error {
	if err := os.MkdirAll(cfg.Path("bin"), 0755); err != nil {
		return err
	}
	target := cfg.DotnetLink()
	_ = os.Remove(target)
	return os.Symlink(source, target)
}
