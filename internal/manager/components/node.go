package components

import (
	"context"
	"fmt"
	"io"
	"runtime"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/host"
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

// InstallNode installs the official Node runtime, or links an adequate host
// Node when host-first selection applies.
func (s *Service) InstallNode(ctx context.Context, force bool, stdout io.Writer) (NodeResult, error) {
	if provider := s.Provider("node"); provider.Source == host.SourceHost {
		result, err := node.InstallHost(s.Config, provider.Path, provider.Version)
		if err != nil {
			return result, err
		}
		if err := core.RecordComponents(s.Config.Home, map[string]string{"node": provider.Version}); err != nil {
			return result, err
		}
		if stdout != nil {
			fmt.Fprintf(stdout, "node: host %s (%s)\n", provider.Path, provider.Version)
		}
		return result, nil
	}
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
