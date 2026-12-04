package components

import (
	"context"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	xtoolcomponent "github.com/tekibo/idev/internal/tools/installers/xtool"
)

// MultiPlatformXtoolSpec is the x86sim xtool source build plan.
type MultiPlatformXtoolSpec = xtoolcomponent.MultiPlatformSpec

// MultiPlatformXtoolPlan returns the separate multi-platform xtool plan.
func (s *Service) MultiPlatformXtoolPlan() MultiPlatformXtoolSpec {
	return xtoolcomponent.NewMultiPlatformSpec(s.Config)
}

// InstallMultiPlatformXtool builds the x86sim xtool at its own pin.
func (s *Service) InstallMultiPlatformXtool(ctx context.Context, force bool, stdout, stderr io.Writer) (XtoolResult, error) {
	result, err := xtoolcomponent.InstallMultiPlatform(ctx, s.Config, s.Runner, force, stdout, stderr)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"xtool-mp": result.Pin}); err != nil {
		return result, err
	}
	return result, nil
}
