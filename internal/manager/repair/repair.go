// Package repair re-registers the private root after it moves.
package repair

import (
	"context"
	"fmt"

	"github.com/tekibo/idev/internal/manager/auth"
	"github.com/tekibo/idev/internal/platform/authstate"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Action reports one repaired wrapper or registration.
type Action struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Result reports one repair run.
type Result struct {
	Home     string           `json:"home"`
	Actions  []Action         `json:"actions"`
	Auth     authstate.Result `json:"auth"`
	OldRoots []string         `json:"old_roots,omitempty"`
	BindPlan []string         `json:"bind_plan,omitempty"`
}

// Run re-registers the SDK and wrappers, repairs the auth links, and prints the
// host bind-mount fallback for any stale old root.
func Run(ctx context.Context, cfg config.Config, runner execx.Runner, authService *auth.Service) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := cfg.RequireMounted(); err != nil {
		return Result{}, err
	}
	layout := authstate.For(cfg)
	if err := layout.RequireHome(); err != nil {
		return Result{}, err
	}
	oldRoots := staleRoots(cfg)
	result := Result{Home: cfg.Home, OldRoots: oldRoots, BindPlan: bindPlan(cfg.Home, oldRoots)}
	authResult, err := authService.Preflight(false)
	if err != nil {
		return result, err
	}
	result.Auth = authResult
	actions, err := wrapperActions(ctx, cfg, runner, oldRoots)
	if err != nil {
		return result, err
	}
	sdk, err := sdkAction(cfg, runner, oldRoots)
	if err != nil {
		return result, err
	}
	result.Actions = append(actions, sdk)
	return result, nil
}

func action(id, status, path, detail string) Action {
	return Action{ID: id, Status: status, Path: path, Detail: detail}
}

func skip(id, detail string) Action {
	return action(id, "skipped", "", detail)
}

func repaired(id, path string) Action {
	return action(id, "repaired", path, "")
}

func failed(id string, err error) Action {
	return action(id, "failed", "", fmt.Sprintf("%v", err))
}
