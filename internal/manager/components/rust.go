package components

import (
	"context"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/tools/installers/rust"
)

// RustSpec is the private rustup toolchain install plan.
type RustSpec = rust.Spec

// RustResult is one private toolchain install result.
type RustResult = rust.Result

// RustPlan returns the pinned private toolchain plan.
func (s *Service) RustPlan() (RustSpec, error) {
	return rust.ForArch(s.Config, runtime.GOARCH)
}

// InstallRust downloads the pinned rustup-init and installs the iOS targets.
func (s *Service) InstallRust(ctx context.Context, force bool, stdout io.Writer) (RustResult, error) {
	result, err := rust.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"rust-toolchain": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
