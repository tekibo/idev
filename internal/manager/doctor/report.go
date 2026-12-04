package doctor

import (
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/manifest"
	"github.com/tekibo/idev/internal/platform/system"
)

// Report is the full diagnostic snapshot.
type Report struct {
	Version   string         `json:"version"`
	Home      string         `json:"home"`
	Distro    string         `json:"distro"`
	HostFloor *system.Floor  `json:"host_floor,omitempty"`
	Checks    []Check        `json:"checks"`
	Summary   map[string]int `json:"summary"`
}

// Build creates the report with the host floor and private checks.
func Build(cfg config.Config, project string) Report {
	runner := execx.Exec{}
	floor := system.BuildFloor()
	checks := append([]Check{}, floor.Checks...)
	checks = append(checks, privateChecks(cfg, project, runner)...)
	return Report{
		Version:   manifest.Version,
		Home:      cfg.Home,
		Distro:    floor.Distro,
		HostFloor: &floor,
		Checks:    checks,
		Summary:   summarize(checks),
	}
}

// BuildPrivate creates a report without the host-floor probes.
func BuildPrivate(cfg config.Config, project string) Report {
	checks := privateChecks(cfg, project, execx.Exec{})
	return Report{
		Version: manifest.Version,
		Home:    cfg.Home,
		Distro:  system.DistroName(),
		Checks:  checks,
		Summary: summarize(checks),
	}
}

func summarize(checks []Check) map[string]int {
	summary := map[string]int{}
	for _, check := range checks {
		summary[check.Status]++
	}
	return summary
}

// CriticalMissing reports whether a critical check failed.
func (r Report) CriticalMissing() bool {
	for _, check := range r.Checks {
		if check.Critical && !check.OK() {
			return true
		}
	}
	return false
}
