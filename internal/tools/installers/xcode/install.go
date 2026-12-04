package xcode

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/release"
)

// Install installs the generic Xcode arm under $IDEV_HOME/xcode.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, spec Spec, force bool, stdout, stderr io.Writer) (Result, error) {
	if !config.IsExec(cfg.PythonBin()) {
		return Result{}, ErrPythonMissing
	}
	if !config.IsExec(filepath.Join(cfg.SwiftBin(), "swift")) {
		return Result{}, ErrSwiftMissing
	}
	result := Result{Root: spec.Root, Payload: spec.Payload, Sweetpad: spec.Sweetpad, Bin: spec.Bin, SDKView: spec.SDKView}
	for _, dir := range []string{spec.Tmp, spec.DerivedData} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return result, err
		}
	}
	payloadNew, err := installPayload(ctx, cfg, spec, force)
	if err != nil {
		return result, err
	}
	result.PayloadNew = payloadNew
	sweetpadNew, err := installSweetpad(ctx, cfg, runner, spec, force, stdout)
	if err != nil {
		return result, err
	}
	result.SweetpadNew = sweetpadNew
	if err := installWrappers(spec); err != nil {
		return result, err
	}
	view, err := ensureView(cfg, runner, spec, force)
	if err != nil {
		return result, err
	}
	result.SDKView = view.View
	result.SDKSource = view.Source
	result.SDKReady = view.Ready
	result.Already = !force && !payloadNew && !sweetpadNew && view.Already
	return result, nil
}

func installPayload(ctx context.Context, cfg config.Config, spec Spec, force bool) (bool, error) {
	marker := filepath.Join(spec.Payload, ".idev-payload-version")
	if !force {
		if data, err := os.ReadFile(marker); err == nil && string(data) == spec.PayloadVersion {
			if config.IsFile(filepath.Join(spec.Payload, "linux-bin", "xcodebuild")) {
				return false, nil
			}
		}
	}
	if spec.Component.URL == "" || spec.Component.SHA256 == "" {
		return false, fmt.Errorf("release: xcode component is missing from the manifest")
	}
	if _, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, spec.Component, spec.Payload, cfg.Path("cache", "downloads")); err != nil {
		return false, err
	}
	if !config.IsFile(filepath.Join(spec.Payload, "linux-bin", "xcodebuild")) {
		return false, ErrPayloadMissing
	}
	if err := os.WriteFile(marker, []byte(spec.PayloadVersion), 0644); err != nil {
		return false, err
	}
	return true, nil
}

func installWrappers(spec Spec) error {
	if err := os.MkdirAll(spec.Bin, 0755); err != nil {
		return err
	}
	names, err := os.ReadDir(filepath.Join(spec.Payload, "bin"))
	if err != nil {
		return ErrPayloadMissing
	}
	for _, entry := range names {
		if entry.IsDir() {
			continue
		}
		link := filepath.Join(spec.Bin, entry.Name())
		_ = os.Remove(link)
		if err := os.Symlink(filepath.Join("..", "arm", "bin", entry.Name()), link); err != nil {
			return err
		}
	}
	return nil
}

func linkSweetpad(spec Spec) error {
	current := filepath.Join(spec.Root, "current")
	_ = os.Remove(current)
	return os.Symlink(filepath.Base(spec.SweetpadRoot), current)
}

func verifySweetpad(runner execx.Runner, cfg config.Config, spec Spec) error {
	output, err := runner.Output(execx.Command{Name: spec.Sweetpad, Args: []string{"--version"}, Env: cfg.XcodeEnv()})
	if err != nil {
		return err
	}
	if !strings.Contains(string(output), spec.SweetpadPin) {
		return fmt.Errorf("%w: %s", ErrSweetpadVersion, firstLine(string(output)))
	}
	return nil
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}
