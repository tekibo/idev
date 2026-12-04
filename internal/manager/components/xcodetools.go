package components

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/release"
	"github.com/tekibo/idev/internal/tools/installers/xcodetools"
)

// XcodeToolsSpec is the Carthage/XcodeGen/Tuist install plan.
type XcodeToolsSpec = xcodetools.Spec

// XcodeToolsResult is one xcode-tools install result.
type XcodeToolsResult = xcodetools.Result

// XcodeToolsPlan returns the pinned xcode-tools plan.
func (s *Service) XcodeToolsPlan() (XcodeToolsSpec, error) {
	if s.Config.SourcesErr != nil {
		return XcodeToolsSpec{}, s.Config.SourcesErr
	}
	manifest, err := release.Load(s.Config.Sources.Release.Manifest)
	if err != nil {
		return XcodeToolsSpec{}, err
	}
	component, ok := manifest.Components["xcode-tools"]
	if !ok {
		return XcodeToolsSpec{}, fmt.Errorf("release: xcode-tools component missing; publish xcode-tools-$VERSION.tar.gz")
	}
	return xcodetools.NewSpec(s.Config, component), nil
}

// InstallXcodeTools installs the payload and builds Carthage, XcodeGen and
// Tuist with the private Swift toolchain.
func (s *Service) InstallXcodeTools(ctx context.Context, force bool, stdout, stderr io.Writer) (XcodeToolsResult, error) {
	spec, err := s.XcodeToolsPlan()
	if err != nil {
		return XcodeToolsResult{}, err
	}
	result, err := xcodetools.Install(ctx, s.Config, s.Runner, spec, force, stdout, stderr)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"xcode-tools": spec.PayloadVersion}); err != nil {
		return result, err
	}
	return result, nil
}
