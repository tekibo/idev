package repair

import (
	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
)

// stateAction re-records the installed component versions after a move. The
// file contains versions only, so this is a verified no-op on a normal repair.
func stateAction(cfg config.Config) (Action, error) {
	recorded, err := core.LoadComponents(cfg.Home)
	if err != nil {
		return failed("state", err), err
	}
	if len(recorded) == 0 {
		return skip("state", "no component records"), nil
	}
	if err := core.RecordComponents(cfg.Home, recorded); err != nil {
		return failed("state", err), err
	}
	return repaired("state", core.ComponentsPath(cfg.Home)), nil
}
