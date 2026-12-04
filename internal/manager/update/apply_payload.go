package update

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/release"
)

func (s *Service) applyManager(ctx context.Context, manifestFile release.Manifest,
	stdout, stderr io.Writer) error {
	name := "idev-" + runtime.GOOS + "-" + runtime.GOARCH
	item, ok := manifestFile.Components[name]
	if !ok {
		return fmt.Errorf("release: component %s missing", name)
	}
	target, err := os.Executable()
	if err != nil {
		return err
	}
	if err := release.FetchBinary(ctx, s.Config.Sources.Release.Manifest, item, "idev", target,
		s.Config.Path("cache", "downloads")); err != nil {
		return err
	}
	s.refreshAgents(ctx, target, stdout, stderr)
	return nil
}

func (s *Service) applyPayload(ctx context.Context, manifestFile release.Manifest, component string, stdout, stderr io.Writer) error {
	item, ok := manifestFile.Components[component]
	if !ok {
		return fmt.Errorf("release: component %s missing", component)
	}
	target := s.Config.PayloadPath(component)
	if component == "dotnet" {
		target = s.Config.DotnetPayload()
	}
	if _, err := release.Fetch(ctx, s.Config.Sources.Release.Manifest, item, target, s.Config.Path("cache", "downloads")); err != nil {
		return err
	}
	if component == "apple-tools" {
		if _, err := s.Components.InstallAppleTools(ctx, true, stdout, stderr); err != nil {
			return err
		}
	}
	if component == "shells" {
		if _, err := s.Components.InstallShells(ctx, true, stdout); err != nil {
			return err
		}
	}
	if component == "xcode-tools" {
		if _, err := s.Components.InstallXcodeTools(ctx, true, stdout, stderr); err != nil {
			return err
		}
	}
	return core.RecordComponents(s.Config.Home, map[string]string{component: item.Version})
}
