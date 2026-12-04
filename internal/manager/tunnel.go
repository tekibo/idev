package manager

import (
	"context"
	"io"

	"github.com/tekibo/idev/internal/tools/device"
)

// TunnelOptions describes one network transport command.
type TunnelOptions = device.TunnelOptions

// TunnelStatus reports the userspace transport and remote devices.
type TunnelStatus = device.TunnelStatus

// TunnelMode selects the network transport.
type TunnelMode = device.TunnelMode

// Tunnel transports.
const (
	TunnelUserspace = device.TunnelUserspace
	TunnelTunneld   = device.TunnelTunneld
)

// RunTunnelInstall runs the network install command.
func (a *App) RunTunnelInstall(ctx context.Context, bundle string, opts TunnelOptions,
	stdin io.Reader, stdout, stderr io.Writer, jsonMode bool) error {
	command, err := a.TunnelInstallCommand(bundle, opts)
	if err != nil {
		return err
	}
	return a.RunCommand(ctx, command.Name, command.Args, command.Env, "",
		stdin, stdout, stderr, jsonMode)
}

// RunTunnelLaunch runs the network launch command.
func (a *App) RunTunnelLaunch(ctx context.Context, bundleID string, opts TunnelOptions,
	stdin io.Reader, stdout, stderr io.Writer, jsonMode bool) error {
	command, err := a.TunnelLaunchCommand(bundleID, opts)
	if err != nil {
		return err
	}
	return a.RunCommand(ctx, command.Name, command.Args, command.Env, "",
		stdin, stdout, stderr, jsonMode)
}

// RunTunnelPair runs the RemotePairing pair command.
func (a *App) RunTunnelPair(ctx context.Context, args []string,
	stdin io.Reader, stdout, stderr io.Writer, jsonMode bool) error {
	command, err := a.TunnelPairCommand(args)
	if err != nil {
		return err
	}
	return a.RunCommand(ctx, command.Name, command.Args, command.Env, "",
		stdin, stdout, stderr, jsonMode)
}
