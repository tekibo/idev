package cocoapods

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

// installRuby downloads the pinned Homebrew portable Ruby and installs the
// version directory as the private interpreter prefix.
func installRuby(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool, stdout io.Writer) error {
	if !force && installedRuby(runner, spec) {
		return nil
	}
	if err := spec.validateRuby(); err != nil {
		return err
	}
	work := cfg.Path("cache", "ruby-"+spec.RubyVersion+"-"+spec.Arch)
	defer func() { _ = os.RemoveAll(work) }()
	component := release.Component{Version: spec.RubyVersion, URL: spec.URL, SHA256: spec.SHA256}
	if _, err := release.FetchProgress(ctx, "", component, work, cfg.Path("cache", "downloads"), download.Log(stdout, "Ruby")); err != nil {
		return fmt.Errorf("portable Ruby: %w", err)
	}
	source := filepath.Join(work, spec.RubyVersion)
	if !config.IsExec(filepath.Join(source, "bin", "ruby")) {
		return fmt.Errorf("%w: %s", ErrRubyLayout, source)
	}
	if err := os.MkdirAll(filepath.Dir(spec.RubyRoot), 0755); err != nil {
		return err
	}
	if err := os.RemoveAll(spec.RubyRoot); err != nil {
		return err
	}
	if err := os.RemoveAll(spec.GemRoot); err != nil {
		return err
	}
	if err := os.Rename(source, spec.RubyRoot); err != nil {
		return err
	}
	if stdout != nil {
		fmt.Fprintf(stdout, "Ruby: %s (portable, %s)\n", spec.RubyVersion, spec.Arch)
	}
	return nil
}

func installedRuby(runner execx.Runner, spec Spec) bool {
	if !config.IsExec(filepath.Join(spec.RubyRoot, "bin", "ruby")) {
		return false
	}
	version, err := rubyVersion(runner, spec)
	return err == nil && version == spec.RubyVersion
}

func rubyVersion(runner execx.Runner, spec Spec) (string, error) {
	var output bytes.Buffer
	err := runner.Run(execx.Command{
		Name:   filepath.Join(spec.RubyRoot, "bin", "ruby"),
		Args:   []string{"--version"},
		Env:    []string{"LANG=C.UTF-8", "LC_ALL=C.UTF-8"},
		Stdout: &output,
		Stderr: &output,
	})
	fields := strings.Fields(output.String())
	if err != nil || len(fields) < 2 {
		return "", fmt.Errorf("%w: %s", ErrRubyVersion, strings.TrimSpace(output.String()))
	}
	return fields[1], nil
}
