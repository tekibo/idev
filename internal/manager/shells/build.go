package shells

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func build(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan,
	stdout, stderr io.Writer, extra []string) error {
	tool := filepath.Join(cfg.XcodePayload(), "bin", "build-project")
	if !config.IsExec(tool) {
		return fmt.Errorf("the xcode arm is missing at %s; run idev setup --xcode", cfg.XcodeBuildBin())
	}
	if !config.IsFile(filepath.Join(cfg.XcodeSDKView(), "info.json")) {
		return fmt.Errorf("the xcode arm SDK view is missing at %s; run idev setup --xcode", cfg.XcodeSDKView())
	}
	args := []string{"--kind", "xcodeproj", plan.NativeDir}
	if plan.Device {
		args = append(args, "--device")
	}
	if plan.Release {
		args = append(args, "--release")
	}
	args = append(args, extra...)
	fmt.Fprintf(stdout, "== xcode arm: %s\n", plan.NativeDir)
	command := execx.Command{
		Name: tool, Args: args, Dir: plan.Project, Env: cfg.ShellEnv(),
		Stdout: stdout, Stderr: stderr,
	}
	if err := runner.RunContext(ctx, command); err != nil {
		return fmt.Errorf("the generated Xcode project's build: %w", err)
	}
	return nil
}
