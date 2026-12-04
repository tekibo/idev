package repair

import (
	"context"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/xtool"
)

func wrapperActions(ctx context.Context, cfg config.Config, runner execx.Runner, oldRoots []string) ([]Action, error) {
	actions := []Action{}
	installed, err := xtool.RepairShim(cfg)
	if err != nil {
		return actions, err
	}
	if installed {
		actions = append(actions, repaired("xtool", cfg.XtoolLink()))
	} else {
		actions = append(actions, skip("xtool", "not installed"))
	}
	swiftAction, err := swiftRepair(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, swiftAction)
	pythonAction, err := pythonRepair(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, pythonAction)
	pymobileAction, err := pymobileRepair(cfg, oldRoots)
	if err != nil {
		return actions, err
	}
	actions = append(actions, pymobileAction)
	runtimeAction, err := runtimeRepair(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, runtimeAction)
	podAction, err := cocoapodsAction(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, podAction)
	agentAction, err := agentsAction(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, agentAction)
	state, err := stateAction(cfg)
	if err != nil {
		return actions, err
	}
	actions = append(actions, state)
	ipadAction, err := ipadAction(ctx, cfg, runner)
	if err != nil {
		return actions, err
	}
	return append(actions, ipadAction), nil
}
