package godot

import (
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
)

// Status is one Godot editor inspection.
type Status struct {
	Installed   bool   `json:"installed"`
	Version     string `json:"version,omitempty"`
	Editor      string `json:"editor,omitempty"`
	Templates   string `json:"templates,omitempty"`
	IOSTemplate bool   `json:"ios_template"`
	PinMismatch bool   `json:"pin_mismatch,omitempty"`
}

// Inspect reads the installed editor and template without changing them.
func Inspect(cfg config.Config) Status {
	status := Status{Version: cfg.GodotVersion()}
	if _, err := ForArch(cfg, HostArch()); err != nil {
		return status
	}
	editor := cfg.GodotEditor(HostArch())
	status.Editor = editor
	status.Templates = cfg.GodotTemplates()
	status.Installed = config.IsExec(editor)
	status.IOSTemplate = config.IsFile(cfg.GodotIOSTemplate())
	if record, err := ReadRecord(cfg); err == nil && record.Version != "" {
		status.Version = record.Version
		status.PinMismatch = record.Version != cfg.GodotVersion()
	}
	return status
}

// Verify reports the missing editor and template.
func Verify(cfg config.Config) error {
	if provider := cfg.Provider("godot"); provider.Source == "host" {
		if !config.IsExec(provider.Path) {
			return ErrInstall
		}
		return nil
	}
	status := Inspect(cfg)
	if !status.Installed || !status.IOSTemplate || status.PinMismatch {
		return ErrInstall
	}
	return nil
}

// Supported reports whether this host has a pinned editor.
func Supported() bool {
	return runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"
}
