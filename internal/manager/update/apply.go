package update

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// UpdateApply installs one component from the release manifest.
func (s *Service) UpdateApply(ctx context.Context, component string, stdout, stderr io.Writer) error {
	if s.Config.SourcesErr != nil {
		return s.Config.SourcesErr
	}
	if err := config.EnsureSources(s.Config.Home); err != nil {
		return err
	}
	manifestFile, err := release.Load(s.Config.Sources.Release.Manifest)
	if err != nil {
		return err
	}
	switch component {
	case "react-native", "apple-tools", "flutter", "kmp", "rust", "dotnet", "xcode-tools", "nativescript", "games", "shells":
		return s.applyPayload(ctx, manifestFile, component, stdout, stderr)
	case "xtool":
		_, err := s.Components.InstallXtool(ctx, true, false, stdout, stderr)
		return err
	case "xcode":
		_, err := s.Components.InstallXcode(ctx, true, stdout, stderr)
		return err
	case "runtime":
		_, err := s.Components.InstallRuntime(ctx, true, stdout)
		return err
	case "swift":
		_, err := s.Components.InstallSwift(ctx, true, stdout)
		return err
	case "python":
		_, err := s.Components.InstallPython(ctx, true, stdout)
		return err
	case "node":
		_, err := s.Components.InstallNode(ctx, true, stdout)
		return err
	case "rcodesign":
		_, err := s.Components.InstallRcodesign(ctx, true)
		return err
	case "ipsw":
		_, err := s.Components.InstallIpsw(ctx, true)
		return err
	case "swift-build":
		_, err := s.Components.InstallSwiftBuild(ctx, true, stdout, stderr)
		return err
	case "pymobiledevice3":
		_, err := s.Components.InstallPymobile(ctx, true, stdout, stderr)
		return err
	case "cocoapods":
		_, err := s.Components.InstallCocoaPods(ctx, true, stdout, stderr)
		return err
	case "rust-toolchain":
		_, err := s.Components.InstallRust(ctx, true, stdout)
		return err
	case "dotnet-toolchain":
		_, err := s.Components.InstallDotnet(ctx, true, stdout, stderr)
		return err
	case "godot-toolchain":
		_, err := s.Components.InstallGodot(ctx, true, stdout)
		return err
	case "idev":
		return s.applyManager(ctx, manifestFile, stdout, stderr)
	default:
		return fmt.Errorf("unknown component %q", component)
	}
}

// UpdateApplyAll installs every outdated component, then reconciles the manager.
func (s *Service) UpdateApplyAll(ctx context.Context, stdout, stderr io.Writer) error {
	updates, err := s.UpdateCheck()
	if err != nil {
		return err
	}
	for _, update := range updates {
		if update.Current || update.Component == "idev" {
			continue
		}
		if update.Installed == "" {
			// First install belongs to setup; update only reconciles what
			// this root already owns.
			continue
		}
		if err := s.UpdateApply(ctx, update.Component, stdout, stderr); err != nil {
			return err
		}
	}
	return s.UpdateApply(ctx, "idev", stdout, stderr)
}
