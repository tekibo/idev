package manager

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
)

// SDKMultiPlatformPlan is the verified toolset and OAM set for this host.
type SDKMultiPlatformPlan struct {
	Xtool   string
	Toolset config.ArchivePin
	OAM     config.ArchivePin
	Stamp   string
}

// SDKMultiPlatformPlan validates the pins that do not need Xcode.
func (a *App) SDKMultiPlatformPlan() (SDKMultiPlatformPlan, error) {
	cfg := a.Config
	toolset, ok := cfg.MultiPlatformToolset()
	if !ok {
		return SDKMultiPlatformPlan{}, fmt.Errorf("multi-platform SDK: no toolset pin for %q", cfg.RuntimePackageArch())
	}
	oam, ok := cfg.MultiPlatformOAM()
	if !ok {
		return SDKMultiPlatformPlan{}, fmt.Errorf("multi-platform SDK: no OAM runtime pin for %q", cfg.RuntimePackageArch())
	}
	return SDKMultiPlatformPlan{
		Xtool: cfg.MultiPlatformXtoolBin(), Toolset: toolset, OAM: oam,
		Stamp: cfg.MultiPlatform().SDKStamp,
	}, nil
}
