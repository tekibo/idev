package manager

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/darwin"
)

// SDKBuildOptions selects the pinned multi-platform SDK build.
type SDKBuildOptions struct {
	XIP     string `json:"xip"`
	Out     string `json:"out"`
	Install bool   `json:"install"`
}

// SDKBuildResult reports the built bundle and its verified state.
type SDKBuildResult struct {
	Bundle    string   `json:"bundle"`
	Stamp     string   `json:"stamp"`
	Platforms []string `json:"platforms"`
	Missing   []string `json:"missing_platforms,omitempty"`
	Installed bool     `json:"installed"`
	// AppleDoubleRemoved counts macOS ._ files deleted from an Xcode.app input.
	AppleDoubleRemoved int `json:"apple_double_removed,omitempty"`
}

// BuildSDK builds the SDK from Xcode with the pinned archives and asserts its stamp.
func (a *App) BuildSDK(ctx context.Context, opts SDKBuildOptions, stdout, stderr io.Writer) (SDKBuildResult, error) {
	var result SDKBuildResult
	cfg := a.Config
	if !cfg.MultiPlatformXtoolReady() {
		return result, fmt.Errorf("multi-platform xtool not installed at %s; run idev setup --multi-platform", cfg.MultiPlatformXtoolBin())
	}
	plan, err := a.SDKMultiPlatformPlan()
	if err != nil {
		return result, err
	}
	if opts.XIP == "" || opts.Out == "" {
		return result, fmt.Errorf("usage: idev sdk build <Xcode.xip|Xcode.app> <outdir> [--install]")
	}
	info, err := os.Stat(opts.XIP)
	if err != nil {
		return result, fmt.Errorf("Xcode input not found: %s", opts.XIP)
	}
	if info.IsDir() {
		removed, err := darwin.RemoveAppleDouble(opts.XIP)
		if err != nil {
			return result, fmt.Errorf("Xcode tree: %w (make it readable and writable, or copy it with COPYFILE_DISABLE=1)", err)
		}
		result.AppleDoubleRemoved = removed
	}
	toolset, err := a.fetchSDKArchive(ctx, "toolset", plan.Toolset)
	if err != nil {
		return result, err
	}
	oam, err := a.fetchSDKArchive(ctx, "oam", plan.OAM)
	if err != nil {
		return result, err
	}
	env := append(cfg.BaseEnv(), "XTL_TOOLSET_TARBALL="+toolset, "XTL_OAM_TARBALL="+oam)
	if err := a.Runner.Run(execx.Command{
		Name: plan.Xtool, Args: []string{"sdk", "build", opts.XIP, opts.Out},
		Env: env, Stdout: stdout, Stderr: stderr,
	}); err != nil {
		return result, err
	}
	bundle := sdkBundlePath(opts.Out)
	result.Bundle = bundle
	result.Stamp = config.SDKStampAt(bundle)
	if result.Stamp != plan.Stamp {
		return result, fmt.Errorf("SDK stamp %q, expected %q; rebuild from %s (a slim SDK cannot be updated in place)", result.Stamp, plan.Stamp, opts.XIP)
	}
	result.Platforms = config.SDKPlatformsAt(bundle)
	result.Missing = config.MissingPlatforms(result.Platforms)
	if len(result.Missing) > 0 {
		return result, fmt.Errorf("SDK is missing platforms: %v", result.Missing)
	}
	if opts.Install {
		if err := a.Runner.Run(execx.Command{
			Name: plan.Xtool, Args: []string{"sdk", "install", bundle},
			Env: env, Stdout: stdout, Stderr: stderr,
		}); err != nil {
			return result, err
		}
		result.Installed = true
	}
	return result, nil
}

func (a *App) fetchSDKArchive(ctx context.Context, label string, pin config.ArchivePin) (string, error) {
	target := a.Config.Path("cache", "downloads", filepath.Base(pin.URL))
	if err := download.File(ctx, pin.URL, pin.SHA256, target, nil); err != nil {
		return "", fmt.Errorf("multi-platform %s: %w", label, err)
	}
	return target, nil
}

func sdkBundlePath(out string) string {
	if config.IsFile(filepath.Join(out, "info.json")) {
		return out
	}
	return filepath.Join(out, "darwin.xtoolsdk")
}
