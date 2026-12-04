package components

import (
	"context"
	"io"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/tools/installers/godot"
)

// GodotResult is one pinned Godot install result.
type GodotResult = godot.Result

// InstallGodot downloads the pinned editor and iOS export template.
func (s *Service) InstallGodot(ctx context.Context, force bool, stdout io.Writer) (GodotResult, error) {
	result, err := godot.Install(ctx, s.Config, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"godot-toolchain": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
