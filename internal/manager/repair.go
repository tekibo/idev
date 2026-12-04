package manager

import (
	"context"

	"github.com/tekibo/idev/internal/manager/repair"
)

// RepairResult is one relocation repair report.
type RepairResult = repair.Result

// RepairAction is one repaired wrapper or registration.
type RepairAction = repair.Action

// Repair re-registers the private root after it moves.
func (a *App) Repair(ctx context.Context) (RepairResult, error) {
	return repair.Run(ctx, a.Config, a.Runner, a.AuthService)
}
