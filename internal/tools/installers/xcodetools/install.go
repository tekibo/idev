package xcodetools

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Install extracts the payload and builds each pinned tool with the private
// Swift toolchain.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool,
	stdout, stderr io.Writer) (Result, error) {
	if !config.IsExec(filepath.Join(cfg.SwiftBin(), "swift")) {
		return Result{}, ErrSwiftMissing
	}
	if !config.IsExec(cfg.PythonBin()) {
		return Result{}, ErrPythonMissing
	}
	if !config.IsExec(filepath.Join(cfg.RuntimeBin(), "git")) {
		return Result{}, ErrGitMissing
	}
	result := Result{Root: spec.Root, Payload: spec.Payload, Bin: spec.Bin, Already: true}
	if err := os.MkdirAll(spec.Tmp, 0755); err != nil {
		return result, err
	}
	newPayload, err := ensurePayload(ctx, cfg, spec, force, stdout)
	if err != nil {
		return result, err
	}
	result.PayloadNew = newPayload
	if err := installWrappers(spec); err != nil {
		return result, err
	}
	for _, tool := range spec.Tools {
		toolResult, err := installTool(cfg, runner, spec, tool, force, stdout, stderr)
		if err != nil {
			return result, err
		}
		result.Tools = append(result.Tools, toolResult)
		if toolResult.New {
			result.Already = false
		}
	}
	if newPayload {
		result.Already = false
	}
	return result, nil
}

func installTool(cfg config.Config, runner execx.Runner, spec Spec, tool Tool, force bool,
	stdout, stderr io.Writer) (ToolResult, error) {
	result := ToolResult{Name: tool.Name, Version: tool.Version, Path: tool.Wrapper}
	if !force && toolReady(cfg, runner, tool) == nil {
		return result, nil
	}
	if force {
		if err := os.RemoveAll(tool.Root); err != nil {
			return result, err
		}
	}
	if !config.IsFile(tool.Script) {
		return result, fmt.Errorf("%w: %s", ErrPayloadMissing, tool.Script)
	}
	if err := checkScriptPin(tool); err != nil {
		return result, err
	}
	if err := os.Chmod(tool.Script, 0755); err != nil {
		return result, err
	}
	err := runner.Run(execx.Command{
		Name: tool.Script, Dir: filepath.Dir(tool.Script),
		Env: cfg.XcodeToolsEnv(), Stdout: stdout, Stderr: stderr,
	})
	if err != nil {
		return result, fmt.Errorf("%w: %s: %v", ErrToolInstall, tool.Name, err)
	}
	if err := writeStamp(tool); err != nil {
		return result, err
	}
	if err := toolReady(cfg, runner, tool); err != nil {
		return result, err
	}
	result.New = true
	return result, nil
}

func writeStamp(tool Tool) error {
	if err := os.MkdirAll(tool.Root, 0755); err != nil {
		return err
	}
	data := fmt.Sprintf("repo=%s\nversion=%s\ncommit=%s\n", tool.Repo, tool.Version, tool.Commit)
	return os.WriteFile(filepath.Join(tool.Root, ".idev-source"), []byte(data), 0644)
}

func checkScriptPin(tool Tool) error {
	data, err := os.ReadFile(tool.Script)
	if err != nil {
		return err
	}
	for _, want := range []string{"VERSION=" + tool.Version, "COMMIT=" + tool.Commit} {
		if !strings.Contains(string(data), want) {
			return fmt.Errorf("%w: %s does not pin %s", ErrToolInstall, tool.Script, want)
		}
	}
	return nil
}
