package components

import (
	"context"
	"fmt"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/tools/installers/python"
)

// PythonSpec is the private portable Python install plan.
type PythonSpec = python.Spec

// PythonResult is one portable Python install result.
type PythonResult = python.Result

// PythonPlan returns the pinned portable Python plan.
func (s *Service) PythonPlan() (PythonSpec, error) {
	return python.ForArch(s.Config, runtime.GOARCH)
}

// InstallPython downloads, verifies, and links the portable Python, or links
// an adequate host interpreter when host-first selection applies.
func (s *Service) InstallPython(ctx context.Context, force bool, stdout io.Writer) (PythonResult, error) {
	if provider := s.Provider("python"); provider.Source == host.SourceHost {
		result, err := python.InstallHost(s.Config, provider.Path, provider.Version)
		if err != nil {
			return result, err
		}
		if err := core.RecordComponents(s.Config.Home, map[string]string{"python": provider.Version}); err != nil {
			return result, err
		}
		if stdout != nil {
			fmt.Fprintf(stdout, "python: host %s (%s)\n", provider.Path, provider.Version)
		}
		return result, nil
	}
	result, err := python.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"python": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
