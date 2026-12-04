package components

import (
	"context"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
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

// InstallPython downloads, verifies, and links the portable Python.
func (s *Service) InstallPython(ctx context.Context, force bool, stdout io.Writer) (PythonResult, error) {
	result, err := python.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"python": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
