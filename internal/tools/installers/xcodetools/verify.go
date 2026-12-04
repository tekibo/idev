package xcodetools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func installWrappers(spec Spec) error {
	if err := os.MkdirAll(spec.Bin, 0755); err != nil {
		return err
	}
	for _, tool := range spec.Tools {
		source := filepath.Join(spec.Payload, tool.Name, "bin", tool.Name)
		if !config.IsFile(source) {
			return fmt.Errorf("%w: %s", ErrPayloadMissing, source)
		}
		if err := os.Chmod(source, 0755); err != nil {
			return err
		}
		link := filepath.Join(spec.Bin, tool.Name)
		_ = os.Remove(link)
		if err := os.Symlink(filepath.Join("..", "payload", tool.Name, "bin", tool.Name), link); err != nil {
			return err
		}
	}
	return nil
}

func toolReady(cfg config.Config, runner execx.Runner, tool Tool) error {
	if !config.IsExec(tool.Wrapper) {
		return fmt.Errorf("%w: %s is missing", ErrToolInstall, tool.Wrapper)
	}
	if _, err := os.Stat(tool.Dest); err != nil {
		return fmt.Errorf("%w: %s is missing", ErrToolInstall, tool.Dest)
	}
	if err := stampMatches(tool); err != nil {
		return err
	}
	output, err := runner.Output(execx.Command{
		Name: tool.Wrapper, Args: tool.VersionArgs, Env: cfg.XcodeToolsEnv(),
	})
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrToolInstall, tool.Name, err)
	}
	if !strings.Contains(string(output), tool.Version) {
		return fmt.Errorf("%w: %s does not report %s", ErrToolInstall, tool.Name, tool.Version)
	}
	return nil
}

func stampMatches(tool Tool) error {
	data, err := os.ReadFile(filepath.Join(tool.Root, ".idev-source"))
	if err != nil {
		return fmt.Errorf("%w: %s has no provenance stamp", ErrToolInstall, tool.Name)
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, ok := strings.CutPrefix(line, "commit=")
		if ok && value == tool.Commit {
			return nil
		}
	}
	return fmt.Errorf("%w: %s is not the pinned commit %s", ErrToolInstall, tool.Name, tool.Commit)
}

// Verify reports whether every tool is installed at its pinned version.
func Verify(cfg config.Config, runner execx.Runner, spec Spec) error {
	for _, tool := range spec.Tools {
		if err := toolReady(cfg, runner, tool); err != nil {
			return err
		}
	}
	return nil
}
