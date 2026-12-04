package doctor

import (
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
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
	cfg = withProviders(cfg, runner)
	floor := system.BuildFloor()
	checks := append([]Check{}, floor.Checks...)
	checks = append(checks, hostToolChecks(cfg, runner)...)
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
	runner := execx.Exec{}
	cfg = withProviders(cfg, runner)
	checks := hostToolChecks(cfg, runner)
	checks = append(checks, privateChecks(cfg, project, runner)...)
	return Report{
		Version: manifest.Version,
		Home:    cfg.Home,
		Distro:  system.DistroName(),
		Checks:  checks,
		Summary: summarize(checks),
	}
}

// withProviders probes the host when setup has not persisted a selection yet.
func withProviders(cfg config.Config, runner execx.Runner) config.Config {
	if cfg.PrivateMode() || len(cfg.Providers.Providers) > 0 {
		return cfg
	}
	cfg.Providers = host.Decide(runner, cfg.Home)
	return cfg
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
