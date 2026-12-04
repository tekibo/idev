package runtime

import (
	"path/filepath"
	"sort"

	"github.com/tekibo/idev/internal/platform/config"
)

// ComponentStatus is one runtime component's install state.
type ComponentStatus struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Bin       string `json:"bin,omitempty"`
	Installed bool   `json:"installed"`
}

// Status is the installed runtime report.
type Status struct {
	Installed  bool              `json:"installed"`
	Base       string            `json:"base,omitempty"`
	Arch       string            `json:"arch,omitempty"`
	Root       string            `json:"root"`
	Loader     string            `json:"loader,omitempty"`
	Socket     string            `json:"socket,omitempty"`
	HostSocket bool              `json:"host_socket"`
	Components []ComponentStatus `json:"components"`
}

// Inspect reports the installed runtime without changing anything.
func Inspect(cfg config.Config) Status {
	status := Status{
		Root:       cfg.RuntimeRoot(),
		Socket:     cfg.UsbmuxdSocketAddress(),
		HostSocket: config.SocketLive("/var/run/usbmuxd"),
	}
	report, err := LoadReport(cfg)
	if err != nil {
		return status
	}
	status.Installed = cfg.RuntimeInstalled()
	status.Base = report.Base
	status.Arch = report.Arch
	status.Loader = filepath.Join(cfg.RuntimeRootFS(), filepath.FromSlash(report.Loader))
	names := make([]string, 0, len(report.Components))
	for name := range report.Components {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		component := report.Components[name]
		bin := component.Bins[0]
		status.Components = append(status.Components, ComponentStatus{
			Name: name, Version: component.Version,
			Bin:       filepath.Join(cfg.RuntimeBin(), bin),
			Installed: isExec(filepath.Join(cfg.RuntimeBin(), bin)),
		})
	}
	return status
}
