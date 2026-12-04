package components

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	native "github.com/tekibo/idev/internal/tools/installers/runtime"
)

// RuntimeSpec is the pinned native runtime install plan.
type RuntimeSpec = native.Spec

// RuntimeResult is one native runtime install result.
type RuntimeResult = native.Result

// RuntimeStatus is the installed native runtime report.
type RuntimeStatus = native.Status

// RuntimePlan returns the pinned native runtime install plan.
func (s *Service) RuntimePlan() (RuntimeSpec, error) {
	return native.NewSpec(s.Config)
}

// RuntimeStatus reads the installed native runtime.
func (s *Service) RuntimeStatus() RuntimeStatus {
	return native.Inspect(s.Config)
}

// InstallRuntime downloads and installs the pinned native runtime.
func (s *Service) InstallRuntime(ctx context.Context, force bool, stdout io.Writer) (RuntimeResult, error) {
	if s.Config.SourcesErr != nil {
		return RuntimeResult{}, s.Config.SourcesErr
	}
	result, err := native.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	recorded := map[string]string{"runtime": s.Config.Lock.Runtime.Base, "runtime-arch": result.Arch}
	for name, version := range result.Versions {
		recorded[name] = version
	}
	if err := core.RecordComponents(s.Config.Home, recorded); err != nil {
		return result, err
	}
	return result, nil
}

// RunUsbmuxd runs the private usbmuxd in the foreground on a private socket.
// It refuses to compete with a host daemon and never daemonises.
func (s *Service) RunUsbmuxd(ctx context.Context, socket string, stdout, stderr io.Writer) error {
	if !s.Config.RuntimeInstalled() {
		return fmt.Errorf("private runtime not installed; run idev setup --runtime")
	}
	if socket == "" {
		socket = s.Config.RuntimeSocket()
	}
	if config.IsFile("/var/run/usbmuxd") {
		return fmt.Errorf("host usbmuxd is running at /var/run/usbmuxd; idev will not start a second daemon")
	}
	if config.IsFile(socket) {
		if config.SocketLive(socket) {
			return fmt.Errorf("private usbmuxd is already listening at %s", socket)
		}
		_ = os.Remove(socket)
	}
	dir := filepath.Dir(socket)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return s.Runner.Run(execx.Command{
		Name: s.Config.Path("bin", "usbmuxd"),
		Args: []string{"-f", "-S", socket, "-C", dir, "-P", filepath.Join(dir, "usbmuxd.pid")},
		Env:  s.Config.NativeEnv(), Stdout: stdout, Stderr: stderr,
	})
}
