// Package xcodetools installs Carthage, XcodeGen and Tuist for the xcode arm.
package xcodetools

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// Tool is one pinned source-built tool.
type Tool struct {
	Name        string
	Repo        string
	Version     string
	Commit      string
	Root        string
	Dest        string
	Script      string
	Wrapper     string
	VersionArgs []string
}

// Spec is one xcode-tools install plan.
type Spec struct {
	Root           string
	Payload        string
	Bin            string
	Tmp            string
	PayloadVersion string
	Component      release.Component
	Tools          []Tool
}

// ToolResult reports one tool install.
type ToolResult struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Path    string `json:"path"`
	New     bool   `json:"new"`
}

// Result reports one xcode-tools install.
type Result struct {
	Root       string       `json:"root"`
	Payload    string       `json:"payload"`
	Bin        string       `json:"bin"`
	Tools      []ToolResult `json:"tools"`
	PayloadNew bool         `json:"payload_new"`
	Already    bool         `json:"already"`
}

// NewSpec returns the install plan from the manager config and manifest.
func NewSpec(cfg config.Config, component release.Component) Spec {
	root := cfg.XcodeToolsRoot()
	payload := cfg.XcodeToolsPayload()
	bin := cfg.XcodeToolsBin()
	build := func(name string, args []string) Tool {
		pin := cfg.XcodeToolPin(name)
		return Tool{
			Name: name, Repo: pin.Repo, Version: pin.Version, Commit: pin.Commit,
			Root:    cfg.XcodeToolsToolRoot(name),
			Dest:    filepath.Join(cfg.XcodeToolsToolRoot(name), name+"-"+pin.Version),
			Script:  filepath.Join(payload, name, "install.sh"),
			Wrapper: filepath.Join(bin, name), VersionArgs: args,
		}
	}
	return Spec{
		Root: root, Payload: payload, Bin: bin, Tmp: cfg.XcodeToolsTmp(),
		PayloadVersion: component.Version, Component: component,
		Tools: []Tool{
			build("carthage", []string{"version"}),
			build("xcodegen", []string{"version"}),
			build("tuist", []string{"version"}),
		},
	}
}
