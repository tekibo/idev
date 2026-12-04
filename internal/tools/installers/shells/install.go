package shells

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Install runs npm ci in the private npm prefix and verifies both CLIs.
func Install(ctx context.Context, cfg config.Config, runner execx.ContextRunner, force bool, stdout io.Writer) (Result, error) {
	spec := For(cfg)
	result := Result{Prefix: spec.Prefix, Versions: spec.Versions}
	if !config.IsExec(spec.Node) || !config.IsExec(spec.Npm) {
		return result, fmt.Errorf("private Node is missing at %s; run idev setup --node", spec.Node)
	}
	if !config.IsFile(spec.Manifest) || !config.IsFile(spec.Lock) {
		return result, missing(spec.Lock)
	}
	if !force {
		if status := Inspect(cfg, runner); status.Installed {
			result.Already = true
			return result, nil
		}
	}
	if force {
		if err := os.RemoveAll(cfg.ShellModules()); err != nil {
			return result, err
		}
	}
	if err := os.MkdirAll(spec.Cache, 0755); err != nil {
		return result, err
	}
	command := execx.Command{
		Name: spec.Npm,
		Args: []string{"ci", "--omit=dev", "--no-audit", "--no-fund", "--ignore-scripts"},
		Dir:  spec.Prefix, Env: cfg.ShellEnv(), Stdout: stdout, Stderr: stdout,
	}
	if err := runner.RunContext(ctx, command); err != nil {
		return result, fmt.Errorf("npm ci in %s: %w", spec.Prefix, err)
	}
	if err := Verify(cfg, runner); err != nil {
		return result, err
	}
	return result, nil
}

// Verify runs both CLIs on the private Node and checks the pin.
func Verify(cfg config.Config, runner execx.Runner) error {
	node := cfg.NodeBin()
	if !config.IsExec(node) {
		return fmt.Errorf("private Node is missing at %s; run idev setup --node", node)
	}
	for _, kind := range []string{"capacitor", "cordova"} {
		path := binPath(cfg, kind)
		if !config.IsFile(path) {
			return fmt.Errorf("%s CLI is missing at %s", kind, path)
		}
		want := cfg.ShellCLIVersion(kind)
		output, err := runner.Output(execx.Command{Name: node, Args: []string{path, "--version"}, Env: cfg.ShellEnv()})
		if err != nil || !strings.Contains(string(output), want) {
			return fmt.Errorf("%s --version does not match %s at %s", kind, want, path)
		}
	}
	return nil
}

// Inspect reports the installed shell CLI versions without changing anything.
func Inspect(cfg config.Config, runner execx.Runner) Status {
	status := Status{Prefix: cfg.ShellPrefix(), CLIs: map[string]string{}}
	node := cfg.NodeBin()
	if !config.IsExec(node) {
		status.Detail = "private Node is missing at " + node
		return status
	}
	for _, kind := range []string{"capacitor", "cordova"} {
		path := binPath(cfg, kind)
		if !config.IsFile(path) {
			status.Detail = kind + " CLI is missing at " + path
			return status
		}
		output, err := runner.Output(execx.Command{Name: node, Args: []string{path, "--version"}, Env: cfg.ShellEnv()})
		if err != nil {
			status.Detail = kind + ": " + err.Error()
			return status
		}
		status.CLIs[kind] = firstLine(string(output))
	}
	status.Installed = true
	status.Detail = cfg.ShellPrefix()
	return status
}

func firstLine(value string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(value), "\n")
	return strings.TrimSpace(line)
}
