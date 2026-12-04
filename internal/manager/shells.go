package manager

import (
	"context"
	"fmt"
	"io"

	"github.com/tekibo/idev/internal/manager/components"
	"github.com/tekibo/idev/internal/manager/shells"
	"github.com/tekibo/idev/internal/platform/config"
)

// Shell front ends and actions exposed to the CLI.
const (
	ShellCapacitor = "capacitor"
	ShellIonic     = "ionic"
	ShellCordova   = "cordova"
	ShellAdd       = "add"
	ShellSync      = "sync"
	ShellPrepare   = "prepare"
	ShellBuild     = "build"
)

// ShellPlan is one shell action on one project.
type ShellPlan = shells.Plan

// ShellsPlan is the private shell CLI install plan.
type ShellsPlan = components.ShellsSpec

// ShellsStatus reports the installed private shell CLIs.
type ShellsStatus = components.ShellsStatus

// ShellsResult is one shell CLI install result.
type ShellsResult = components.ShellsResult

// ShellPlanFor detects the project and resolves the shell CLI.
func (a *App) ShellPlanFor(dir, kind, action string) (ShellPlan, error) {
	return shells.PlanFor(a.Config, dir, shells.Kind(kind), action)
}

// RunShell executes one shell action on the private Node runtime.
func (a *App) RunShell(ctx context.Context, plan ShellPlan, stdout, stderr io.Writer, extra []string) error {
	return shells.Run(ctx, a.Config, a.Runner, plan, stdout, stderr, extra)
}

// ShellsStatus reports the installed private shell CLIs.
func (a *App) ShellsStatus() ShellsStatus {
	return a.ComponentsService.ShellsStatus()
}

// ShellsPlan returns the private npm prefix plan.
func (a *App) ShellsPlan() ShellsPlan {
	return a.ComponentsService.ShellsPlan()
}

// InstallShells runs npm ci for the pinned shell CLIs.
func (a *App) InstallShells(ctx context.Context, force bool, stdout io.Writer) (ShellsResult, error) {
	return a.ComponentsService.InstallShells(ctx, force, stdout)
}

// ShellsSetup installs the shells payload and its private npm prefix.
func (a *App) ShellsSetup(ctx context.Context, force bool, stdout io.Writer) (ShellsResult, error) {
	if _, err := a.SetupPayloads(ctx, []string{"shells"}, stdout); err != nil {
		return ShellsResult{}, err
	}
	return a.InstallShells(ctx, force, stdout)
}

// ShellsReady reports whether the payload and both CLIs are installed.
func (a *App) ShellsReady() error {
	plan := a.ComponentsService.ShellsPlan()
	if !config.IsFile(plan.Lock) {
		return fmt.Errorf("shell CLI payload is missing at %s; run idev setup --flow shells", plan.Lock)
	}
	return nil
}
