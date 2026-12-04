package components

import (
	"context"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/node"
)

// NodeSpec is the official Node install plan.
type NodeSpec = node.Spec

// NodeResult is one Node install result.
type NodeResult = node.Result

// NodePlan returns the official Node install plan.
func (s *Service) NodePlan() (NodeSpec, error) {
	return node.ForArch(s.Config, runtime.GOARCH)
}

// InstallNode installs the official Node runtime.
func (s *Service) InstallNode(ctx context.Context, force bool, stdout io.Writer) (NodeResult, error) {
	if err := config.EnsureSources(s.Config.Home); err != nil {
		return NodeResult{}, err
	}
	result, err := node.Install(ctx, s.Config, s.Runner, force, stdout)
	if err != nil {
		return result, err
	}
	if err := core.RecordComponents(s.Config.Home, map[string]string{"node": result.Version}); err != nil {
		return result, err
	}
	return result, nil
}
