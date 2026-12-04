package shells

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/shells"
)

// Run executes one shell action on the private Node runtime.
func Run(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan,
	stdout, stderr io.Writer, extra []string) error {
	if (plan.Action == ActionSync || plan.Action == ActionPrepare) && !config.IsDir(plan.NativeDir) {
		return fmt.Errorf("%s: no Xcode project at %s yet; run idev %s add", plan.Label, plan.NativeDir, plan.Kind)
	}
	if err := ensureDeps(ctx, cfg, runner, plan, stdout); err != nil {
		return err
	}
	cli, version, local := resolveCLI(cfg, plan.Project, Kind(plan.Kind))
	plan.CLI, plan.CLIVersion, plan.Local = cli, version, local
	if err := ensureCLI(ctx, cfg, runner, plan, stdout); err != nil {
		return err
	}
	switch Kind(plan.Kind) {
	case Capacitor, Ionic:
		if err := runCapacitor(ctx, cfg, runner, plan, stdout, stderr, extra); err != nil {
			return err
		}
	default:
		if err := runCordova(ctx, cfg, runner, plan, stdout, stderr, extra); err != nil {
			return err
		}
	}
	if plan.Action == ActionBuild {
		return build(ctx, cfg, runner, plan, stdout, stderr, extra)
	}
	if !config.IsDir(plan.NativeDir) {
		return fmt.Errorf("%s: the shell wrote no Xcode project at %s", plan.Kind, plan.NativeDir)
	}
	fmt.Fprintf(stdout, "native: %s\n", plan.NativeDir)
	return nil
}

func runCapacitor(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan,
	stdout, stderr io.Writer, extra []string) error {
	add := []string{"add", "ios"}
	sync := []string{"sync", "ios"}
	switch plan.Action {
	case ActionAdd:
		return runCLI(ctx, cfg, runner, plan, add, stdout, stderr, extra)
	case ActionSync:
		return runCLI(ctx, cfg, runner, plan, sync, stdout, stderr, extra)
	case ActionBuild:
		if !config.IsDir(plan.NativeDir) {
			if err := runCLI(ctx, cfg, runner, plan, add, stdout, stderr, nil); err != nil {
				return err
			}
		}
		return runCLI(ctx, cfg, runner, plan, sync, stdout, stderr, nil)
	default:
		return fmt.Errorf("%s supports add, sync and build (not %q)", plan.Kind, plan.Action)
	}
}

func runCordova(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan,
	stdout, stderr io.Writer, extra []string) error {
	prepare := []string{"prepare", "ios", "--no-telemetry"}
	switch plan.Action {
	case ActionAdd:
		return runCLI(ctx, cfg, runner, plan, []string{"platform", "add", "ios", "--no-telemetry"}, stdout, stderr, extra)
	case ActionPrepare, ActionBuild:
		if !config.IsDir(plan.NativeDir) {
			if err := runCLI(ctx, cfg, runner, plan, []string{"platform", "add", "ios", "--no-telemetry"}, stdout, stderr, nil); err != nil {
				return err
			}
		}
		return runCLI(ctx, cfg, runner, plan, prepare, stdout, stderr, extra)
	default:
		return fmt.Errorf("cordova supports add, prepare and build (not %q)", plan.Action)
	}
}

func runCLI(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan,
	args []string, stdout, stderr io.Writer, extra []string) error {
	fmt.Fprintf(stdout, "== %s %v\n", plan.Kind, append(args, extra...))
	command := execx.Command{
		Name: cfg.NodeBin(), Args: append([]string{plan.CLI}, append(args, extra...)...),
		Dir: plan.Project, Env: cfg.ShellEnv(), Stdout: stdout, Stderr: stderr,
	}
	if err := runner.RunContext(ctx, command); err != nil {
		return fmt.Errorf("%s: %w", plan.Kind, err)
	}
	return nil
}

func ensureCLI(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan, stdout io.Writer) error {
	if plan.Local || config.IsFile(plan.CLI) {
		return nil
	}
	if !config.IsFile(cfg.ShellLock()) {
		return fmt.Errorf("shell CLI payload is missing at %s; run idev setup --flow shells", cfg.ShellLock())
	}
	_, err := shells.Install(ctx, cfg, runner, false, stdout)
	return err
}
