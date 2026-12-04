package devices

import (
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/device"
)

// TunnelInstallCommand builds the network install command.
func (s *Service) TunnelInstallCommand(bundle string, opts device.TunnelOptions) (execx.Command, error) {
	return s.Device.TunnelInstallCommand(bundle, opts)
}

// TunnelLaunchCommand builds the network launch command.
func (s *Service) TunnelLaunchCommand(bundleID string, opts device.TunnelOptions) (execx.Command, error) {
	return s.Device.TunnelLaunchCommand(bundleID, opts)
}

// TunnelPairCommand builds the RemotePairing pair command.
func (s *Service) TunnelPairCommand(args []string) (execx.Command, error) {
	return s.Device.TunnelPairCommand(args)
}

// TunnelStatus probes the private transport and remote devices.
func (s *Service) TunnelStatus(browse bool) device.TunnelStatus {
	return s.Device.TunnelStatus(browse)
}
