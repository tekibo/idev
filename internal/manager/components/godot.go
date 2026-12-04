package components

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/tools/installers/godot"
)

// GodotResult is one pinned Godot install result.
type GodotResult = godot.Result

// InstallGodot uses a host Godot editor when selected, otherwise downloads
// the pinned editor and iOS export template into $IDEV_HOME.
func (s *Service) InstallGodot(ctx context.Context, force bool, stdout io.Writer) (GodotResult, error) {
	if provider := s.Provider("godot"); provider.Source == "host" {
		if stdout != nil {
			fmt.Fprintf(stdout, "godot: host %s (%s)\n", provider.Path, provider.Version)
		}
		return GodotResult{Version: provider.Version, Root: provider.Path, Editor: provider.Path, Already: true}, nil
	}
	result, err := godot.Install(ctx, s.Config, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"godot-toolchain": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
