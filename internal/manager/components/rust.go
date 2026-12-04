package components

import (
	"context"
	"fmt"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/host"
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

// InstallRust downloads the pinned rustup-init and installs the iOS targets,
// or links an adequate host Rust toolchain.
func (s *Service) InstallRust(ctx context.Context, force bool, stdout io.Writer) (RustResult, error) {
	if provider := s.Provider("rust"); provider.Source == host.SourceHost {
		result, err := rust.InstallHost(s.Config, provider.Path)
		if err != nil {
			return result, err
		}
		if err := core.RecordComponents(s.Config.Home, map[string]string{"rust-toolchain": "host"}); err != nil {
			return result, err
		}
		if stdout != nil {
			fmt.Fprintf(stdout, "rust: host %s (%s)\n", provider.Path, provider.Version)
		}
		return result, nil
	}
	result, err := rust.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"rust-toolchain": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
