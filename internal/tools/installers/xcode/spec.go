// Package xcode installs the generic Xcode arm: sweetpad on Swift Build, its
// own Darwin SDK view, and the xcodebuild/xcbuild commands.
package xcode

import (
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// Spec is one generic Xcode arm install plan.
type Spec struct {
	Root            string
	Payload         string
	Bin             string
	SDKView         string
	SDKStamp        string
	SweetpadRoot    string
	Sweetpad        string
	Tmp             string
	DerivedData     string
	PayloadVersion  string
	SweetpadPin     string
	Component       release.Component
	SweetpadArchive Pin
}

// Pin is the pinned sweetpad archive for one architecture.
type Pin struct {
	Version string
	URL     string
	SHA256  string
}

// Result reports one arm install.
type Result struct {
	Root        string
	Payload     string
	Sweetpad    string
	Bin         string
	SDKView     string
	SDKSource   string
	SDKReady    bool
	Already     bool
	PayloadNew  bool
	SweetpadNew bool
}

// NewSpec returns the install plan from the manager config and manifest.
func NewSpec(cfg config.Config, component release.Component) Spec {
	archive, _ := cfg.XcodeSweetpadArchive(runtime.GOARCH)
	return Spec{
		Root:            cfg.XcodeArmRoot(),
		Payload:         cfg.XcodePayload(),
		Bin:             cfg.XcodeBin(),
		SDKView:         cfg.XcodeSDKView(),
		SDKStamp:        cfg.XcodeSDKViewStamp(),
		SweetpadRoot:    cfg.XcodeSweetpadRoot(),
		Sweetpad:        cfg.XcodeSweetpad(),
		Tmp:             cfg.XcodeTmp(),
		DerivedData:     cfg.XcodeDerivedData(),
		PayloadVersion:  component.Version,
		SweetpadPin:     cfg.Lock.Idev.Sweetpad.Version,
		Component:       component,
		SweetpadArchive: Pin{Version: cfg.Lock.Idev.Sweetpad.Version, URL: archive.URL, SHA256: archive.SHA256},
	}
}
