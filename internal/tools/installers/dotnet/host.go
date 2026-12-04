package dotnet

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// InstallHost links an adequate host .NET SDK into the private layout. The
// SDK, workload and shared frameworks are read-only links; the NuGet cache,
// CLI home, payload and Xcode stand-in stay private.
func InstallHost(cfg config.Config, runner execx.Runner, dotnetPath string, stdout, stderr io.Writer) (Result, error) {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	if !cfg.DarwinSDKReady() {
		return Result{}, fmt.Errorf("Darwin SDK not found at %s; run idev sdk install <Xcode.xip>",
			cfg.Path(".config", "swiftpm", "swift-sdks", "darwin.artifactbundle"))
	}
	if !config.IsFile(filepath.Join(spec.Payload, "hook", "StartupHook.cs")) {
		return Result{}, fmt.Errorf("dotnet payload missing at %s; run idev setup --flow dotnet", spec.Payload)
	}
	hostRoot, err := hostDotnetRoot(runner, dotnetPath)
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(spec.SDKRoot, 0755); err != nil {
		return Result{}, err
	}
	entries, err := os.ReadDir(hostRoot)
	if err != nil {
		return Result{}, err
	}
	for _, entry := range entries {
		link := filepath.Join(spec.SDKRoot, entry.Name())
		_ = os.Remove(link)
		if err := os.Symlink(filepath.Join(hostRoot, entry.Name()), link); err != nil {
			return Result{}, err
		}
	}
	if err := linkDotnet(cfg, spec.Bin); err != nil {
		return Result{}, err
	}
	iosVersion, err := SDKVersion(cfg, runner)
	if err != nil {
		return Result{}, err
	}
	fmt.Fprintln(stdout, "dotnet: host SDK; building the Linux startup hook")
	if err := buildHook(cfg, spec, runner, stdout, stderr); err != nil {
		return Result{}, err
	}
	if err := createXcodeApp(spec.Root, cfg.SDKRoot(), iosVersion); err != nil {
		return Result{}, err
	}
	return Result{Version: "host", WorkloadVersion: hostWorkload(runner), Root: spec.Root,
		Cache: spec.Cache, Already: true}, nil
}

func hostDotnetRoot(runner execx.Runner, path string) (string, error) {
	output, err := runner.Output(execx.Command{Name: path, Args: []string{"--info"}})
	if err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, "Base Path:") {
				root := strings.TrimSpace(strings.TrimPrefix(line, "Base Path:"))
				if root != "" {
					return root, nil
				}
			}
		}
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Dir(resolved), nil
	}
	return filepath.Dir(path), nil
}

func hostWorkload(runner execx.Runner) string {
	path, err := execx.LookPath("dotnet")
	if err != nil {
		return "host"
	}
	var output bytes.Buffer
	_ = runner.Run(execx.Command{Name: path, Args: []string{"workload", "list"}, Stdout: &output})
	for _, line := range strings.Split(output.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "ios" {
			return fields[1]
		}
	}
	return "host"
}
