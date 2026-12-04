package components

import (
	"context"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/manifest"
	"github.com/tekibo/idev/internal/tools/installers/shells"
)

// ShellsSpec is the private shell CLI install plan.
type ShellsSpec = shells.Spec

// ShellsResult is one shell CLI install result.
type ShellsResult = shells.Result

// ShellsStatus reports the private shell CLIs.
type ShellsStatus = shells.Status

// ShellsPlan returns the private npm prefix plan.
func (s *Service) ShellsPlan() ShellsSpec {
	return shells.For(s.Config)
}

// ShellsStatus reports the installed private shell CLIs.
func (s *Service) ShellsStatus() ShellsStatus {
	return shells.Inspect(s.Config, s.Runner)
}

// InstallShells runs npm ci for the pinned shell CLIs.
func (s *Service) InstallShells(ctx context.Context, force bool, stdout io.Writer) (ShellsResult, error) {
	if err := config.EnsureSources(s.Config.Home); err != nil {
		return ShellsResult{}, err
	}
	result, err := shells.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"shells": manifest.Version}); err != nil {
		return result, err
	}
	return result, nil
}
