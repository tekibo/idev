package rust

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Status is one private Rust toolchain inspection.
type Status struct {
	Installed bool     `json:"installed"`
	Version   string   `json:"version,omitempty"`
	Targets   []string `json:"targets,omitempty"`
	Missing   []string `json:"missing,omitempty"`
}

// Inspect reads the private toolchain without changing it.
func Inspect(cfg config.Config, runner execx.Runner) Status {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil || !config.IsExec(spec.Rustc) {
		return Status{Missing: cfg.RustTargets()}
	}
	status := Status{Installed: true}
	if output, err := runner.Output(execx.Command{
		Name: spec.Rustc, Args: []string{"--version"}, Env: cfg.RustEnv(),
	}); err == nil {
		status.Version = strings.TrimSpace(strings.TrimPrefix(firstLine(string(output)), "rustc "))
	}
	if installed, err := InstalledTargets(cfg, runner); err == nil {
		status.Targets = installed
	}
	status.Missing = missingTargets(cfg.RustTargets(), status.Targets)
	return status
}

// Verify checks the pinned rustup, rustc, cargo, and both iOS targets.
func Verify(cfg config.Config, runner execx.Runner) error {
	spec, err := ForArch(cfg, runtime.GOARCH)
	if err != nil {
		return err
	}
	for _, path := range []string{spec.Rustup, spec.Cargo, spec.Rustc} {
		if !config.IsExec(path) {
			return fmt.Errorf("%w: %s", ErrToolchain, path)
		}
	}
	if err := versionContains(runner, cfg, spec.Rustup, spec.RustupVersion, "--version"); err != nil {
		return err
	}
	if err := versionContains(runner, cfg, spec.Rustc, spec.Version, "--version"); err != nil {
		return err
	}
	if err := versionContains(runner, cfg, spec.Cargo, spec.Version, "--version"); err != nil {
		return err
	}
	installed, err := InstalledTargets(cfg, runner)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTargets, err)
	}
	if missing := missingTargets(spec.Targets, installed); len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrTargets, strings.Join(missing, ", "))
	}
	return nil
}

// InstalledTargets lists the rustup standard libraries for the private toolchain.
func InstalledTargets(cfg config.Config, runner execx.Runner) ([]string, error) {
	output, err := runner.Output(execx.Command{
		Name: cfg.RustupBin(), Args: []string{"target", "list", "--installed"}, Env: cfg.RustEnv(),
	})
	if err != nil {
		return nil, err
	}
	installed := strings.Fields(string(output))
	return installed, nil
}

func versionContains(runner execx.Runner, cfg config.Config, path, version string, args ...string) error {
	output, err := runner.Output(execx.Command{Name: path, Args: args, Env: cfg.RustEnv()})
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrToolchain, path, err)
	}
	if !strings.Contains(string(output), version) {
		return fmt.Errorf("%w: %s does not report %s", ErrToolchain, path, version)
	}
	return nil
}

func missingTargets(required, installed []string) []string {
	have := map[string]bool{}
	for _, target := range installed {
		have[target] = true
	}
	missing := []string{}
	for _, target := range required {
		if !have[target] {
			missing = append(missing, target)
		}
	}
	return missing
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}
