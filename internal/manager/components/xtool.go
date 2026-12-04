package components

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/release"
	xtoolcomponent "github.com/tekibo/idev/internal/tools/installers/xtool"
)

// XtoolSpec is the pinned xtool install plan.
type XtoolSpec = xtoolcomponent.Spec

// XtoolResult is the pinned xtool install result.
type XtoolResult = xtoolcomponent.Result

// XtoolPlan returns the prebuilt xtool plan from the release manifest.
func (s *Service) XtoolPlan() (XtoolSpec, error) {
	spec := xtoolcomponent.NewSpec(s.Config)
	if s.Config.SourcesErr != nil {
		return spec, s.Config.SourcesErr
	}
	manifest, err := release.Load(s.Config.Sources.Release.Manifest)
	if err != nil {
		return spec, err
	}
	component, ok := manifest.Components[spec.Component]
	if !ok {
		spec.Blocked = blockedReason(manifest, spec.Component)
		return spec, nil
	}
	spec.Archive = release.Resolve(s.Config.Sources.Release.Manifest, component.URL)
	spec.SHA256 = component.SHA256
	spec.Prebuilt = true
	if component.Version != spec.Pin {
		spec.Blocked = fmt.Sprintf("release %s is %s, lock pin is %s", spec.Component, component.Version, spec.Pin)
	}
	return spec, nil
}

// XtoolSourcePlan returns the source archive plan for maintainer builds.
func (s *Service) XtoolSourcePlan() (XtoolSpec, error) {
	spec := xtoolcomponent.NewSpec(s.Config)
	if s.Config.SourcesErr != nil {
		return spec, s.Config.SourcesErr
	}
	manifest, err := release.Load(s.Config.Sources.Release.Manifest)
	if err != nil {
		return spec, err
	}
	component, ok := manifest.Components["xtool-source"]
	if !ok {
		return spec, fmt.Errorf("release: xtool-source component missing")
	}
	if component.Version != spec.Pin {
		return spec, fmt.Errorf("release: xtool-source %s does not match lock %s", component.Version, spec.Pin)
	}
	spec.Archive = release.Resolve(s.Config.Sources.Release.Manifest, component.URL)
	spec.SHA256 = component.SHA256
	return spec, nil
}

// InstallXtool installs the prebuilt xtool, or builds it from source.
func (s *Service) InstallXtool(ctx context.Context, force, source bool, stdout, stderr io.Writer) (XtoolResult, error) {
	var result XtoolResult
	var err error
	if source {
		spec, planErr := s.XtoolSourcePlan()
		if planErr != nil {
			return result, planErr
		}
		result, err = xtoolcomponent.InstallSource(ctx, s.Config, s.Runner, spec, force, stdout, stderr)
	} else {
		spec, planErr := s.XtoolPlan()
		if planErr != nil {
			return result, planErr
		}
		result, err = xtoolcomponent.InstallPrebuilt(ctx, s.Config, s.Runner, spec, force)
	}
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"xtool": result.Pin}); err != nil {
		return result, err
	}
	return result, nil
}

func blockedReason(manifest release.Manifest, name string) string {
	if blocked, ok := manifest.Blocked[name]; ok {
		reason := blocked.Reason
		if blocked.Source != "" {
			reason += " (" + blocked.Source + ")"
		}
		return reason
	}
	return "release manifest has no " + name + " component"
}
