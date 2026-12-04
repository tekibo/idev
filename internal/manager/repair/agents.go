package repair

import (
	"github.com/tekibo/idev/internal/manager/agents"
	"github.com/tekibo/idev/internal/platform/config"
)

func agentsAction(cfg config.Config) (Action, error) {
	links, skipped, err := agents.RepairLinks(cfg)
	if err != nil {
		return failed("agents", err), err
	}
	if len(links) == 0 && len(skipped) == 0 {
		return skip("agents", "not installed"), nil
	}
	detail := ""
	if len(skipped) > 0 {
		detail = "skipped: " + skipped[0]
	}
	return action("agents", "repaired", cfg.Path("skills"), detail), nil
}
