package shells

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func ensureDeps(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan, stdout io.Writer) error {
	dir := plan.Project
	need := "@capacitor/ios"
	if plan.Kind == string(Cordova) {
		need = "cordova-ios"
	}
	modules := filepath.Join(dir, "node_modules")
	if !config.IsDir(modules) {
		args := []string{"install", "--no-audit", "--no-fund", "--ignore-scripts"}
		if config.IsFile(filepath.Join(dir, "package-lock.json")) {
			args = []string{"ci", "--no-audit", "--no-fund", "--ignore-scripts"}
		}
		if err := npm(ctx, cfg, runner, dir, args, stdout); err != nil {
			return err
		}
	}
	if hasDependency(dir, need) {
		return webBuild(ctx, cfg, runner, plan, stdout)
	}
	if plan.Kind == string(Cordova) {
		return fmt.Errorf("%s: cordova-ios is not in package.json; add it before idev cordova add", dir)
	}
	version := capacitorVersion(cfg, dir)
	if err := npm(ctx, cfg, runner, dir,
		[]string{"install", "--save", "--no-audit", "--no-fund", "--ignore-scripts", need + "@" + version}, stdout); err != nil {
		return err
	}
	return webBuild(ctx, cfg, runner, plan, stdout)
}

func webBuild(ctx context.Context, cfg config.Config, runner execx.ContextRunner, plan Plan, stdout io.Writer) error {
	if plan.Kind == string(Cordova) {
		return nil
	}
	return npmScript(ctx, cfg, runner, plan.Project, plan, stdout)
}

func npmScript(ctx context.Context, cfg config.Config, runner execx.ContextRunner, dir string, plan Plan, stdout io.Writer) error {
	script, ok := buildScript(dir)
	if !ok {
		return nil
	}
	fmt.Fprintf(stdout, "== %s\n", script)
	command := execx.Command{
		Name: cfg.NodeBin(), Args: []string{cfg.NodeNpm(), "run", "build"},
		Dir: dir, Env: cfg.ShellEnv(), Stdout: stdout, Stderr: stdout,
	}
	return runner.RunContext(ctx, command)
}

func buildScript(dir string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return "", false
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return "", false
	}
	return pkg.Scripts["build"], pkg.Scripts["build"] != ""
}

func npm(ctx context.Context, cfg config.Config, runner execx.ContextRunner, dir string, args []string, stdout io.Writer) error {
	if !config.IsExec(cfg.NodeBin()) || !config.IsExec(cfg.NodeNpm()) {
		return fmt.Errorf("private Node is missing at %s; run idev setup --node", cfg.NodeBin())
	}
	fmt.Fprintf(stdout, "== npm %s\n", strings.Join(args, " "))
	command := execx.Command{
		Name: cfg.NodeBin(), Args: append([]string{cfg.NodeNpm()}, args...),
		Dir: dir, Env: cfg.ShellEnv(), Stdout: stdout, Stderr: stdout,
	}
	return runner.RunContext(ctx, command)
}

func hasDependency(dir, name string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return false
	}
	return pkg.Dependencies[name] != "" || pkg.DevDependencies[name] != ""
}

func capacitorVersion(cfg config.Config, dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err == nil {
		var pkg struct {
			Dependencies map[string]string `json:"dependencies"`
		}
		if json.Unmarshal(data, &pkg) == nil {
			if value := strings.TrimLeft(pkg.Dependencies["@capacitor/core"], "^~"); value != "" {
				return value
			}
		}
	}
	return cfg.ShellCLIVersion("capacitor")
}
