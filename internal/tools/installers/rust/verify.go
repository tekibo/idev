package rust

import (
	"fmt"
	"path/filepath"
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

// Inspect reads the private or host Rust toolchain without changing either.
func Inspect(cfg config.Config, runner execx.Runner) Status {
	if cfg.HostProvider("rust") {
		status := Status{Installed: config.IsExec(filepath.Join(cfg.CargoBinDir(), "rustc"))}
		if output, err := runner.Output(execx.Command{
			Name: filepath.Join(cfg.CargoBinDir(), "rustc"), Args: []string{"--version"}, Env: cfg.RustEnv(),
		}); err == nil {
			status.Version = strings.TrimSpace(strings.TrimPrefix(firstLine(string(output)), "rustc "))
		}
		if installed, err := hostTargets(cfg, runner); err == nil {
			status.Targets = installed
		}
		status.Missing = missingTargets(cfg.RustTargets(), status.Targets)
		return status
	}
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

// Verify checks the pinned rustup, rustc, cargo, and both iOS targets. In
// host-first mode it checks the linked host compiler instead.
func Verify(cfg config.Config, runner execx.Runner) error {
	if cfg.HostProvider("rust") {
		return verifyHost(cfg, runner)
	}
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
