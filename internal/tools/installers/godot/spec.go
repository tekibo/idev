// Package godot installs the pinned Godot editor and iOS export template.
package godot

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec pins one Godot editor and its iOS export template.
type Spec struct {
	Version   string
	Arch      string
	Root      string
	Editor    string
	Templates string
	EditorPin config.GodotArchivePin
	Template  config.GodotArchivePin
	Cache     string
}

// ErrPinMissing reports an incomplete Godot pin.
var ErrPinMissing = errors.New("godot: the editor or template pin is missing from sources.lock")

// ErrArch reports an unsupported host architecture.
var ErrArch = errors.New("godot: no Linux editor for this architecture")

// ErrInstall reports an incomplete install.
var ErrInstall = errors.New("godot: the editor or iOS export template is not installed")

// ForArch returns the pinned Godot install plan for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	pin := cfg.Lock.Idev.Games.Godot
	if pin.Version == "" || pin.Templates.URL == "" || pin.Templates.SHA256 == "" {
		return Spec{}, ErrPinMissing
	}
	editor, ok := cfg.GodotEditorArchive(arch)
	if !ok || editor.URL == "" || editor.SHA256 == "" {
		return Spec{}, fmt.Errorf("%w: %s", ErrArch, arch)
	}
	return Spec{
		Version:   pin.Version,
		Arch:      arch,
		Root:      cfg.GodotEditorRoot(),
		Editor:    cfg.GodotEditor(arch),
		Templates: cfg.GodotTemplates(),
		EditorPin: editor,
		Template:  pin.Templates,
		Cache:     cfg.Path("cache", "downloads"),
	}, nil
}

// HostArch maps the Go architecture to the lock key.
func HostArch() string {
	if runtime.GOARCH == "arm64" {
		return "arm64"
	}
	return "amd64"
}
