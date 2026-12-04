package doctor

import (
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/system"
)

func runtimeChecks(cfg config.Config) []Check {
	if cfg.HostProvider("runtime") {
		check := Check{
			ID:        "private.runtime",
			Class:     "private",
			Status:    system.StatusOK,
			FixableBy: system.FixIdev,
			Detail:    "host runtime tools; no private runtime installed",
			Hint:      "use idev --private setup --runtime to force isolation",
		}
		return []Check{check, runtimeSocketCheck(cfg), xtoolCheck(cfg)}
	}
	check := Check{
		ID:        "private.runtime",
		Class:     "private",
		Status:    status(cfg.RuntimeInstalled()),
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --runtime",
		Critical:  true,
	}
	if cfg.RuntimeInstalled() {
		check.Detail = cfg.RuntimeRoot()
	} else {
		check.Detail = "not installed at " + cfg.RuntimeRoot()
	}
	checks := []Check{check, runtimeSocketCheck(cfg), xtoolCheck(cfg)}
	if !cfg.RuntimeInstalled() {
		for _, item := range runtimeProbes {
			checks = append(checks, missingRuntimeCheck(item))
		}
		return checks
	}
	for _, item := range runtimeProbes {
		checks = append(checks, runtimeProbe(cfg, item))
	}
	return checks
}

func runtimeSocketCheck(cfg config.Config) Check {
	check := Check{
		ID:        "private.usbmuxd_socket",
		Class:     "private",
		Status:    system.StatusWarn,
		FixableBy: system.FixUser,
		Hint:      "plug in a device; or run idev runtime usbmuxd in another terminal",
	}
	switch {
	case config.SocketLive("/var/run/usbmuxd"):
		check.Status = system.StatusOK
		check.Detail = "host socket /var/run/usbmuxd"
	case cfg.UsbmuxdSocketAddress() != "":
		check.Status = system.StatusOK
		check.Detail = cfg.UsbmuxdSocketAddress()
	default:
		check.Detail = "no host or private usbmuxd socket; idev does not start a daemon"
	}
	return check
}

func missingRuntimeCheck(item runtimeProbeSpec) Check {
	return Check{
		ID:        item.CheckID,
		Class:     "private",
		Status:    system.StatusMissing,
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --runtime",
		Detail:    "runtime not installed",
		Critical:  true,
	}
}
