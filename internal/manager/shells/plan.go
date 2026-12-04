// Package shells runs Capacitor, Ionic and Cordova apps on the private Node runtime.
package shells

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
	"github.com/tekibo/idev/internal/tools/installers/shells"
)

// Kind is one JavaScript shell front end.
type Kind string

// Shell front ends.
const (
	Capacitor Kind = "capacitor"
	Ionic     Kind = "ionic"
	Cordova   Kind = "cordova"
)

// Actions supported by every shell.
const (
	ActionAdd     = "add"
	ActionSync    = "sync"
	ActionPrepare = "prepare"
	ActionBuild   = "build"
)

// Plan is one shell action on one project.
type Plan struct {
	Kind       string   `json:"kind"`
	Label      string   `json:"label"`
	Project    string   `json:"project"`
	NativeDir  string   `json:"native_dir"`
	CLI        string   `json:"cli"`
	CLIVersion string   `json:"cli_version"`
	Local      bool     `json:"local"`
	Action     string   `json:"action"`
	Device     bool     `json:"device,omitempty"`
	Release    bool     `json:"release,omitempty"`
	Steps      []string `json:"steps,omitempty"`
}

// PlanFor detects the project and resolves the shell CLI for one action.
func PlanFor(cfg config.Config, dir string, kind Kind, action string) (Plan, error) {
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	info := project.Detect(dir)
	if err := checkKind(info, kind); err != nil {
		return Plan{}, err
	}
	cli, version, local := resolveCLI(cfg, dir, kind)
	plan := Plan{
		Kind: string(kind), Label: info.Label, Project: dir,
		NativeDir: project.ShellNativeDir(dir, info.Kind), CLI: cli,
		CLIVersion: version, Local: local, Action: action,
	}
	if action == ActionBuild || action == ActionSync || action == ActionPrepare {
		plan.NativeDir = project.ShellNativeDir(dir, info.Kind)
	}
	plan.Steps = stepsFor(plan)
	return plan, nil
}

func checkKind(info project.Info, kind Kind) error {
	switch kind {
	case Capacitor:
		if info.Kind != project.Capacitor {
			return fmt.Errorf("%s is not a Capacitor project (detected %s at %s)", kind, info.Label, info.Dir)
		}
	case Ionic:
		if info.Kind != project.Capacitor || !info.Ionic {
			return fmt.Errorf("%s is not an Ionic project (detected %s at %s); use idev capacitor for a plain Capacitor app", kind, info.Label, info.Dir)
		}
	case Cordova:
		if info.Kind != project.Cordova {
			return fmt.Errorf("%s is not a Cordova project (detected %s at %s)", kind, info.Label, info.Dir)
		}
	default:
		return fmt.Errorf("unknown shell %q", kind)
	}
	return nil
}

func resolveCLI(cfg config.Config, dir string, kind Kind) (string, string, bool) {
	var local, private, packageDir string
	switch kind {
	case Capacitor, Ionic:
		local = filepath.Join(dir, "node_modules", "@capacitor", "cli", "bin", "capacitor")
		packageDir = filepath.Join(dir, "node_modules", "@capacitor", "cli")
		private = shells.CapacitorBin(cfg)
	default:
		local = filepath.Join(dir, "node_modules", "cordova", "bin", "cordova")
		packageDir = filepath.Join(dir, "node_modules", "cordova")
		private = shells.CordovaBin(cfg)
	}
	if config.IsFile(local) {
		return local, shells.PackageVersion(packageDir), true
	}
	name := "capacitor"
	if kind == Cordova {
		name = "cordova"
	}
	return private, cfg.ShellCLIVersion(name), false
}
