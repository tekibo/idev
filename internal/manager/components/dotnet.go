package components

import (
	"context"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/dotnet"
)

// DotnetSpec is the private .NET SDK install plan.
type DotnetSpec = dotnet.Spec

// DotnetResult is one .NET arm install result.
type DotnetResult = dotnet.Result

// DotnetPlan returns the pinned .NET SDK plan.
func (s *Service) DotnetPlan() (DotnetSpec, error) {
	return dotnet.ForArch(s.Config, runtime.GOARCH)
}

// DotnetSDKVersion reads the Darwin SDK version used to match the workload.
func (s *Service) DotnetSDKVersion() (string, error) {
	return dotnet.SDKVersion(s.Config, s.Runner)
}

// InstallDotnet installs the private .NET SDK and iOS workload.
func (s *Service) InstallDotnet(ctx context.Context, force bool, stdout, stderr io.Writer) (DotnetResult, error) {
	if err := config.EnsureSources(s.Config.Home); err != nil {
		return DotnetResult{}, err
	}
	result, err := dotnet.Install(ctx, s.Config, s.Runner, force, stdout, stderr)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"dotnet-toolchain": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
