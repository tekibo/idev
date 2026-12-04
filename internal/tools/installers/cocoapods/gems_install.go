package cocoapods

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

// installGems installs every gem in gems.lock with the private Ruby. Gems
// already at their pinned version are left untouched; dependencies are ignored
// because the lock is complete.
func installGems(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, stdout, stderr io.Writer) error {
	gems, err := Gems()
	if err != nil {
		return err
	}
	gem := filepath.Join(spec.RubyRoot, "bin", "gem")
	if !config.IsExec(gem) {
		return ErrRubyMissing
	}
	if err := os.MkdirAll(spec.GemRoot, 0755); err != nil {
		return err
	}
	env := gemEnv(cfg)
	for _, item := range gems {
		if err := ctx.Err(); err != nil {
			return err
		}
		if gemInstalled(runner, gem, env, item) {
			continue
		}
		if err := runner.Run(execx.Command{
			Name: gem,
			Args: []string{
				"install", "--no-document", "--ignore-dependencies",
				"--bindir", filepath.Join(spec.GemRoot, "bin"),
				"-v", item.Version, item.Name,
			},
			Env:    env,
			Stdout: stdout,
			Stderr: stderr,
		}); err != nil {
			return fmt.Errorf("install %s %s: %w", item.Name, item.Version, err)
		}
	}
	return nil
}

func gemInstalled(runner execx.Runner, gem string, env []string, item Gem) bool {
	output, err := runner.Output(execx.Command{
		Name: gem,
		Args: []string{"list", "-i", "^" + item.Name + "$", "-v", item.Version},
		Env:  env,
	})
	return err == nil && strings.TrimSpace(string(output)) == "true"
}

func gemEnv(cfg config.Config) []string {
	env := cfg.GemEnv()
	filtered := env[:0]
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "RUBYOPT", "RUBYLIB", "BUNDLE_GEMFILE", "BUNDLER_SETUP":
			continue
		}
		filtered = append(filtered, entry)
	}
	clang := filepath.Join(cfg.SwiftBin(), "clang")
	if config.IsExec(clang) {
		filtered = append(filtered, "CC="+clang, "CXX="+filepath.Join(cfg.SwiftBin(), "clang++"))
	}
	return filtered
}
