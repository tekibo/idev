package dotnet

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Verify checks the private SDK, workload record, startup hook, and Xcode stand-in.
func Verify(cfg config.Config, spec Spec, runner execx.Runner) error {
	output, err := runner.Output(execx.Command{
		Name: spec.Bin,
		Args: []string{"--version"},
		Env:  cfg.DotnetEnv(),
	})
	if err != nil {
		return fmt.Errorf("run %s --version: %w", spec.Bin, err)
	}
	if got := strings.TrimSpace(string(output)); got != spec.Version {
		return fmt.Errorf("%s --version is %q; pinned %s", spec.Bin, got, spec.Version)
	}
	for _, path := range []string{
		filepath.Join(spec.Root, "linuxhost", "LinuxHostHook.dll"),
		filepath.Join(spec.Root, "linuxhost", "libmacshim.so"),
		filepath.Join(spec.Root, "Xcode.app", "Contents", "Info.plist"),
	} {
		if !config.IsFile(path) {
			return fmt.Errorf(".NET arm is incomplete: missing %s", path)
		}
	}
	if _, err := ReadWorkloadVersion(cfg); err != nil {
		return err
	}
	list, err := runner.Output(execx.Command{
		Name: spec.Bin,
		Args: []string{"workload", "list"},
		Env:  cfg.DotnetEnv(),
	})
	if err != nil {
		return fmt.Errorf("dotnet workload list: %w", err)
	}
	if !strings.Contains(strings.ToLower(string(list)), "ios") {
		return fmt.Errorf("dotnet workload list does not report the ios workload")
	}
	return nil
}

// ReadWorkloadVersion returns the installed iOS workload version.
func ReadWorkloadVersion(cfg config.Config) (string, error) {
	data, err := os.ReadFile(cfg.DotnetWorkloadFile())
	if err != nil {
		return "", fmt.Errorf("iOS workload is not recorded at %s; run idev setup --flow dotnet", cfg.DotnetWorkloadFile())
	}
	version := strings.TrimSpace(string(data))
	if version == "" {
		return "", fmt.Errorf("iOS workload record is empty: %s", cfg.DotnetWorkloadFile())
	}
	return version, nil
}

// installed reports a complete previous install.
func installed(cfg config.Config, runner execx.Runner, spec Spec) (string, string, bool) {
	if !config.IsExec(spec.Bin) {
		return "", "", false
	}
	if err := Verify(cfg, spec, runner); err != nil {
		return "", "", false
	}
	workload, err := ReadWorkloadVersion(cfg)
	if err != nil {
		return "", "", false
	}
	return spec.Version, workload, true
}
