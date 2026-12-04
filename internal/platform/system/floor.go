package system

import (
	"runtime"
)

// Floor is the host-floor report.
type Floor struct {
	Host   string  `json:"host"`
	Distro string  `json:"distro"`
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

// BuildFloor probes the host floor. It never looks for or runs a package
// manager, and it never offers to change the host.
func BuildFloor() Floor {
	checks := hostChecks()
	floor := Floor{
		Host:   runtime.GOOS + "/" + runtime.GOARCH,
		Distro: DistroName(),
		OK:     true,
		Checks: checks,
	}
	for _, check := range checks {
		if check.Critical && !check.OK() {
			floor.OK = false
		}
	}
	return floor
}

// Missing returns the first failed host-floor item.
func (f Floor) Missing() (Check, bool) {
	for _, check := range f.Checks {
		if !check.OK() {
			return check, true
		}
	}
	return Check{}, false
}

func hostChecks() []Check {
	return []Check{
		linuxCheck(),
		archCheck(),
		glibcCheck(),
		shellCheck(),
		coreutilsCheck(),
		usbCheck(),
	}
}
