package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
	"github.com/tekibo/idev/internal/tools/device"
)

func tvosChecks(cfg config.Config, runner execx.Runner) []Check {
	status := device.NewWithRunner(cfg, runner).TunnelStatus(true)
	return []Check{tvosTunnelCheck(cfg, status), tvosDeviceCheck(status)}
}

func tvosTunnelCheck(cfg config.Config, status device.TunnelStatus) Check {
	check := Check{
		ID:        "private.tvos_tunnel",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --pymobile",
	}
	if !config.IsExec(cfg.PymobileBin()) || !config.IsExec(cfg.PymobilePython()) ||
		!config.IsExec(cfg.PythonBin()) {
		check.Status = system.StatusMissing
		check.Detail = "expected: " + cfg.PymobileBin() + "; private venv: " + cfg.PymobileRoot() +
			"; private Python: " + cfg.PythonBin()
		return check
	}
	if status.Error != "" {
		check.Status = system.StatusWarn
		check.Detail = status.Error
		return check
	}
	check.Version = status.Version
	if !status.Userspace {
		check.Status = system.StatusMissing
		check.Detail = "pymobiledevice3 " + status.Version + " has no --remotepairing userspace transport"
		check.Hint = "run idev setup --pymobile to install the pinned 11.58.0"
		return check
	}
	check.Status = system.StatusOK
	check.Detail = fmt.Sprintf("userspace RemotePairing (no root); %s; pairing records: %d",
		tunneldDetail(status), status.PairingRecords)
	return check
}

func tvosDeviceCheck(status device.TunnelStatus) Check {
	check := Check{
		ID:        "private.tvos_device",
		Class:     "private",
		FixableBy: system.FixUser,
		Hint:      "run idev tvos pair, then idev tvos status",
	}
	if !status.Userspace {
		check.Status = system.StatusMissing
		check.Detail = "the userspace RemotePairing transport is unavailable"
		return check
	}
	if status.BrowseError != "" {
		check.Status = system.StatusWarn
		check.Detail = "RemotePairing browse: " + status.BrowseError
		return check
	}
	if !status.DeviceReachable {
		check.Status = system.StatusWarn
		check.Detail = "no Apple TV answered on the local network; keep it on the same network, " +
			"or pass --tunnel with an existing tunneld"
		return check
	}
	check.Status = system.StatusOK
	check.Detail = "reachable: " + strings.Join(status.Devices, ", ")
	return check
}

func tunneldDetail(status device.TunnelStatus) string {
	if status.TunneldReachable {
		return "tunneld " + status.Tunneld + " reachable"
	}
	return "tunneld " + status.Tunneld + " not running (optional)"
}
