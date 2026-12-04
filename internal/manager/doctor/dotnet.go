package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

// Dotnet returns the .NET arm check.
func Dotnet(cfg config.Config, runner execx.Runner) Check {
	return dotnetCheck(cfg, runner)
}

func dotnetCheck(cfg config.Config, runner execx.Runner) Check {
	if provider := cfg.Provider("dotnet"); provider.Source == host.SourceHost {
		return Check{
			ID:        "private.dotnet",
			Class:     "private",
			Status:    system.StatusOK,
			FixableBy: system.FixIdev,
			Hint:      "host .NET SDK in use",
			Detail:    "project toolchain (host) " + provider.Path,
			Version:   provider.Version,
		}
	}
	check := Check{
		ID:        "private.dotnet",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --flow dotnet",
	}
	path := cfg.DotnetBin()
	if !config.IsExec(path) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + path
		return check
	}
	output, err := runner.Output(execx.Command{Name: path, Args: []string{"--version"}, Env: cfg.DotnetEnv()})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", path, err)
		return check
	}
	check.Version = strings.TrimSpace(string(output))
	workload := ""
	if data, readErr := os.ReadFile(cfg.DotnetWorkloadFile()); readErr == nil {
		workload = strings.TrimSpace(string(data))
	}
	missing := []string{}
	for _, required := range []string{
		filepath.Join(cfg.DotnetRoot(), "linuxhost", "LinuxHostHook.dll"),
		filepath.Join(cfg.DotnetRoot(), "linuxhost", "libmacshim.so"),
		filepath.Join(cfg.DotnetRoot(), "Xcode.app", "Contents", "Info.plist"),
	} {
		if !config.IsFile(required) {
			missing = append(missing, required)
		}
	}
	if workload == "" {
		missing = append(missing, cfg.DotnetWorkloadFile())
	}
	if len(missing) > 0 {
		check.Status = system.StatusWarn
		check.Detail = "incomplete: " + strings.Join(missing, ", ")
		return check
	}
	check.Status = system.StatusOK
	check.Detail = fmt.Sprintf("%s (iOS workload %s)", cfg.DotnetRoot(), workload)
	return check
}
