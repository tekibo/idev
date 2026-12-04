package dotnet

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Result reports one .NET arm install.
type Result struct {
	Version         string
	WorkloadVersion string
	Root            string
	Cache           string
	Already         bool
}

// Install downloads the private SDK, installs the iOS workload, and builds the host shim.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool,
	stdout, stderr io.Writer) (Result, error) {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	if cfg.SourcesErr != nil {
		return Result{}, cfg.SourcesErr
	}
	for _, dir := range []string{cfg.DotnetTmp(), cfg.DotnetNuGet(), filepath.Join(cfg.DotnetRoot(), "home")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return Result{}, err
		}
	}
	if !cfg.DarwinSDKReady() {
		return Result{}, fmt.Errorf("Darwin SDK not found at %s; run idev sdk install <Xcode.xip>",
			cfg.Path(".config", "swiftpm", "swift-sdks", "darwin.artifactbundle"))
	}
	iosVersion, err := SDKVersion(cfg, runner)
	if err != nil {
		return Result{}, err
	}
	if !force {
		if version, workload, ok := installed(cfg, runner, spec); ok {
			return Result{Version: version, WorkloadVersion: workload, Root: spec.Root, Cache: spec.Cache, Already: true}, nil
		}
	}
	if !config.IsFile(filepath.Join(spec.Payload, "hook", "StartupHook.cs")) {
		return Result{}, fmt.Errorf("dotnet payload missing at %s; run idev setup --flow dotnet", spec.Payload)
	}
	if err := installSDK(ctx, cfg, spec, runner, force, stdout); err != nil {
		return Result{}, err
	}
	fmt.Fprintln(stdout, "dotnet: adding the Linux host to the mono toolchain manifests")
	host, err := hostRID(runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	if _, err := widenManifests(spec.SDKRoot, host); err != nil {
		return Result{}, err
	}
	workload, err := installWorkload(ctx, cfg, spec, iosVersion, runner, stdout, stderr)
	if err != nil {
		return Result{}, err
	}
	if err := buildHook(cfg, spec, runner, stdout, stderr); err != nil {
		return Result{}, err
	}
	fmt.Fprintf(stdout, "dotnet: Xcode.app stand-in for iOS %s\n", iosVersion)
	if err := createXcodeApp(spec.Root, cfg.SDKRoot(), iosVersion); err != nil {
		return Result{}, err
	}
	if err := linkDotnet(cfg, spec.Bin); err != nil {
		return Result{}, err
	}
	if err := Verify(cfg, spec, runner); err != nil {
		return Result{}, err
	}
	return Result{Version: spec.Version, WorkloadVersion: workload, Root: spec.Root, Cache: spec.Cache}, nil
}
