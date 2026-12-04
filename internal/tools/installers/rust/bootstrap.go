package rust

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
)

func installInit(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, stdout io.Writer) error {
	if err := os.MkdirAll(spec.Cache, 0755); err != nil {
		return err
	}
	if err := download.File(ctx, spec.URL, spec.SHA256, spec.Init, download.Log(stdout, "rust")); err != nil {
		return err
	}
	if err := os.Chmod(spec.Init, 0755); err != nil {
		return err
	}
	env := cfg.RustEnvWith(map[string]string{
		"RUSTUP_HOME":                 spec.RustupHome,
		"CARGO_HOME":                  spec.CargoHome,
		"RUSTUP_INIT_SKIP_PATH_CHECK": "yes",
	})
	args := []string{
		"--no-modify-path", "--profile", "minimal",
		"--default-toolchain", spec.Version,
		"--target", strings.Join(spec.Targets, ","), "-y",
	}
	return runner.Run(execx.Command{
		Name: spec.Init, Args: args, Env: env, Stdout: stdout, Stderr: stdout,
	})
}

func addTargets(cfg config.Config, runner execx.Runner, spec Spec, stdout io.Writer) error {
	installed, _ := InstalledTargets(cfg, runner)
	missing := missingTargets(spec.Targets, installed)
	if len(missing) == 0 {
		return nil
	}
	args := append([]string{"target", "add"}, missing...)
	return runner.Run(execx.Command{
		Name: spec.Rustup, Args: args, Env: cfg.RustEnv(), Stdout: stdout, Stderr: stdout,
	})
}

func rustupVersionMatches(cfg config.Config, runner execx.Runner, spec Spec) error {
	output, err := runner.Output(execx.Command{
		Name: spec.Rustup, Args: []string{"--version"}, Env: cfg.RustEnv(),
	})
	if err != nil {
		return err
	}
	if !strings.Contains(string(output), spec.RustupVersion) {
		return fmt.Errorf("%w: rustup does not report %s", ErrToolchain, spec.RustupVersion)
	}
	return nil
}
