package components

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/release"
	"github.com/tekibo/idev/internal/tools/installers/xcode"
)

// XcodeSpec is the generic Xcode arm install plan.
type XcodeSpec = xcode.Spec

// XcodeResult is one generic Xcode arm install result.
type XcodeResult = xcode.Result

// XcodePlan returns the pinned generic Xcode arm plan.
func (s *Service) XcodePlan() (XcodeSpec, error) {
	if s.Config.SourcesErr != nil {
		return XcodeSpec{}, s.Config.SourcesErr
	}
	manifest, err := release.Load(s.Config.Sources.Release.Manifest)
	if err != nil {
		return XcodeSpec{}, err
	}
	component, ok := manifest.Components["xcode"]
	if !ok {
		return XcodeSpec{}, fmt.Errorf("release: xcode component missing; publish xcode-$VERSION.tar.gz")
	}
	return xcode.NewSpec(s.Config, component), nil
}

// InstallXcode installs sweetpad, the arm commands and the arm SDK view.
func (s *Service) InstallXcode(ctx context.Context, force bool, stdout, stderr io.Writer) (XcodeResult, error) {
	spec, err := s.XcodePlan()
	if err != nil {
		return XcodeResult{}, err
	}
	result, err := xcode.Install(ctx, s.Config, s.Runner, spec, force, stdout, stderr)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"xcode": spec.PayloadVersion}); err != nil {
		return result, err
	}
	return result, nil
}
