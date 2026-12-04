package rust

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func verifyHost(cfg config.Config, runner execx.Runner) error {
	for _, name := range []string{"rustc", "cargo"} {
		path := filepath.Join(cfg.CargoBinDir(), name)
		if !config.IsExec(path) {
			return fmt.Errorf("%w: host %s not linked at %s", ErrToolchain, name, path)
		}
		if _, err := runner.Output(execx.Command{Name: path, Args: []string{"--version"}, Env: cfg.RustEnv()}); err != nil {
			return fmt.Errorf("%w: host %s: %v", ErrToolchain, name, err)
		}
	}
	for _, target := range cfg.RustTargets() {
		if _, err := runner.Output(execx.Command{
			Name: filepath.Join(cfg.CargoBinDir(), "rustc"),
			Args: []string{"--print", "target-libdir", "--target", target},
			Env:  cfg.RustEnv(),
		}); err != nil {
			return fmt.Errorf("%w: host Rust has no %s standard library", ErrTargets, target)
		}
	}
	return nil
}

func hostTargets(cfg config.Config, runner execx.Runner) ([]string, error) {
	installed := []string{}
	for _, target := range cfg.RustTargets() {
		if _, err := runner.Output(execx.Command{
			Name: filepath.Join(cfg.CargoBinDir(), "rustc"),
			Args: []string{"--print", "target-libdir", "--target", target},
			Env:  cfg.RustEnv(),
		}); err == nil {
			installed = append(installed, target)
		}
	}
	return installed, nil
}
