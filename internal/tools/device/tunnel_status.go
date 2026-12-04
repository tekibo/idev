package device

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// TunnelStatus reports the private transport and reachable RemotePairing devices.
type TunnelStatus struct {
	Pymobile         string   `json:"pymobile"`
	Python           string   `json:"python"`
	Version          string   `json:"version,omitempty"`
	Userspace        bool     `json:"userspace"`
	Tunneld          string   `json:"tunneld"`
	TunneldReachable bool     `json:"tunneld_reachable"`
	PairingRecords   int      `json:"pairing_records"`
	PairingIDs       []string `json:"pairing_ids,omitempty"`
	Devices          []string `json:"devices,omitempty"`
	DeviceReachable  bool     `json:"device_reachable"`
	Error            string   `json:"error,omitempty"`
	BrowseError      string   `json:"browse_error,omitempty"`
}

// TunnelStatus probes the private venv and optionally browses for network devices.
func (c *Client) TunnelStatus(browse bool) TunnelStatus {
	records := pairingRecords(c.Config)
	status := TunnelStatus{
		Pymobile:       c.Config.PymobileBin(),
		Python:         c.Config.PymobilePython(),
		Tunneld:        c.Config.TunneldAddress(),
		PairingRecords: len(records),
		PairingIDs:     records,
	}
	status.TunneldReachable = tunneldReachable(status.Tunneld)
	if !config.IsExec(status.Pymobile) || !config.IsExec(status.Python) ||
		!config.IsExec(c.Config.PythonBin()) {
		status.Error = c.tunnelError().Error()
		return status
	}
	output, err := c.Runner.Output(execx.Command{Name: status.Pymobile, Args: []string{"version"}})
	if err != nil {
		status.Error = status.Pymobile + ": " + err.Error()
		return status
	}
	status.Version = strings.TrimSpace(strings.SplitN(string(output), "\n", 2)[0])
	status.Userspace = c.supportsUserspace()
	if browse && status.Userspace {
		devices, err := c.browseRemotePairing()
		if err != nil {
			status.BrowseError = err.Error()
		} else {
			status.Devices = devices
			status.DeviceReachable = len(devices) > 0
		}
	}
	return status
}
