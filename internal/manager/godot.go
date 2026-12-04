package manager

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
	"github.com/tekibo/idev/internal/tools/installers/godot"
)

// GodotSpec is the pinned Godot editor install plan.
type GodotSpec = godot.Spec

// GodotResult is one Godot install result.
type GodotResult = godot.Result

// GodotStatus is one Godot editor inspection.
type GodotStatus = godot.Status

// GodotPlanFor returns the pinned Godot editor and template plan.
func (a *App) GodotPlanFor() (GodotSpec, error) {
	return godot.ForArch(a.Config, godot.HostArch())
}

// GodotStatusCheck reads the installed editor and template.
func (a *App) GodotStatusCheck() GodotStatus {
	return godot.Inspect(a.Config)
}

// InstallGodot installs the pinned editor and iOS export template.
func (a *App) InstallGodot(ctx context.Context, force bool, stdout io.Writer) (GodotResult, error) {
	return godot.Install(ctx, a.Config, force, stdout)
}

// GodotExportPlan is one resolved Godot export.
type GodotExportPlan struct {
	Script  string   `json:"script"`
	Args    []string `json:"args"`
	Env     []string `json:"-"`
	Project string   `json:"project"`
	Out     string   `json:"out"`
	Preset  string   `json:"preset,omitempty"`
}

// GodotExportPlanFor validates a project and returns the payload command.
func (a *App) GodotExportPlanFor(projectDir, out, preset string) (GodotExportPlan, error) {
	if projectDir == "" {
		projectDir = a.Config.Project
	}
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		return GodotExportPlan{}, err
	}
	info := project.Detect(abs)
	if info.Kind != project.Godot {
		return GodotExportPlan{}, fmt.Errorf("%s is not a Godot project (no project.godot)", abs)
	}
	if out == "" {
		out = filepath.Join(abs, "build", "godot-ios")
	}
	if out, err = filepath.Abs(out); err != nil {
		return GodotExportPlan{}, err
	}
	if err := godot.Verify(a.Config); err != nil {
		return GodotExportPlan{}, fmt.Errorf("%v; run idev godot setup", err)
	}
	script := filepath.Join(a.Config.GamesPayload(), "godot", "export.sh")
	if !config.IsExec(script) {
		return GodotExportPlan{}, fmt.Errorf("%s not found; run idev setup --flow games", script)
	}
	args := []string{abs, out}
	if preset != "" {
		args = append(args, preset)
	}
	env := config.EnvApply(a.Config.BaseEnv(), map[string]string{
		"IDEV_PYTHON":          a.Config.PythonBin(),
		"IDEV_GODOT_VERSION":   a.Config.GodotVersion(),
		"IDEV_GODOT_EDITOR":    a.Config.GodotEditor(godot.HostArch()),
		"IDEV_GODOT_TEMPLATES": a.Config.GodotTemplates(),
	})
	return GodotExportPlan{Script: script, Args: args, Env: env, Project: abs, Out: out, Preset: preset}, nil
}
