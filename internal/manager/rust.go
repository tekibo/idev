package manager

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/rust"
)

// RustPlan is the private toolchain pin.
type RustPlan = rust.Spec

// RustResult is one toolchain install result.
type RustResult = rust.Result

// RustStatus is one toolchain inspection.
type RustStatus = rust.Status

// RustPlanFor returns the private rustup install plan.
func (a *App) RustPlanFor() (RustPlan, error) {
	return a.ComponentsService.RustPlan()
}

// RustStatus reads the private toolchain and targets.
func (a *App) RustStatus() RustStatus {
	return rust.Inspect(a.Config, a.Runner)
}

// RustCheck verifies the toolchain and links a C probe for both platforms.
func (a *App) RustCheck() error {
	return rust.Check(a.Config, a.Runner)
}

// InstallRust installs the private toolchain and its iOS targets.
func (a *App) InstallRust(ctx context.Context, force bool, stdout io.Writer) (RustResult, error) {
	return a.ComponentsService.InstallRust(ctx, force, stdout)
}

// RustSetup installs the release payload and the private toolchain.
func (a *App) RustSetup(ctx context.Context, force bool, stdout io.Writer) (RustResult, error) {
	if _, err := a.SetupPayloads(ctx, []string{"rust"}, stdout); err != nil {
		return RustResult{}, err
	}
	return a.InstallRust(ctx, force, stdout)
}

// RustCommand returns the private-Python cargo build command.
func (a *App) RustCommand(args []string) (UpstreamCommand, error) {
	if err := rust.Verify(a.Config, a.Runner); err != nil {
		return UpstreamCommand{}, fmt.Errorf("private Rust toolchain is incomplete (%v); run idev rust setup", err)
	}
	script := a.Config.Path("rust", "payload", "build.py")
	if !config.IsFile(script) {
		return UpstreamCommand{}, fmt.Errorf("%s not found; run idev rust setup", script)
	}
	python := a.Config.PythonBin()
	if !config.IsExec(python) {
		return UpstreamCommand{}, fmt.Errorf("private Python missing at %s; run idev setup --python", python)
	}
	if a.Config.SDKRoot() == "" {
		return UpstreamCommand{}, fmt.Errorf("Rust iOS builds need the Darwin SDK at %s; run idev sdk install <Xcode.xip>",
			a.Config.RustDefaultSDKRoot())
	}
	return UpstreamCommand{Name: python, Args: append([]string{script}, args...), Env: a.Config.RustEnv()}, nil
}
