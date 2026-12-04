package config

import (
	"fmt"
	"path/filepath"
	"runtime"
)

// GodotArchivePin is one pinned Godot release archive. SHA512 is the release
// SHA512-SUMS.txt value, recorded beside the computed SHA-256.
type GodotArchivePin struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	SHA512 string `json:"sha512"`
}

// GodotPin is the pinned Godot editor and iOS export template.
type GodotPin struct {
	Version   string                     `json:"version"`
	Editor    map[string]GodotArchivePin `json:"editor"`
	Templates GodotArchivePin            `json:"templates"`
}

// GamesPin is the external game editors and their pinned tooling.
type GamesPin struct {
	Godot GodotPin `json:"godot"`
}

// GamesRoot returns the game shell root.
func (c Config) GamesRoot() string {
	return c.Path("games")
}

// GamesPayload returns the installed game shell scripts.
func (c Config) GamesPayload() string {
	return filepath.Join(c.GamesRoot(), "payload")
}

// GodotRoot returns the Godot editor install root.
func (c Config) GodotRoot() string {
	return filepath.Join(c.GamesRoot(), "godot")
}

// GodotEditorRoot returns the pinned Godot version directory.
func (c Config) GodotEditorRoot() string {
	return filepath.Join(c.GodotRoot(), c.GodotVersion())
}

// GodotEditor returns the pinned Linux editor binary.
func (c Config) GodotEditor(arch string) string {
	name := "Godot_v" + c.GodotVersion() + "-stable_linux." + godotArch(arch)
	return filepath.Join(c.GodotEditorRoot(), name)
}

// GodotHostEditor returns the editor for the running host.
func (c Config) GodotHostEditor() string {
	arch := "amd64"
	if runtime.GOARCH == "arm64" {
		arch = "arm64"
	}
	return c.GodotEditor(arch)
}

// GodotTemplates returns the installed export template directory.
func (c Config) GodotTemplates() string {
	return filepath.Join(c.GodotEditorRoot(), "editor_data", "export_templates", c.GodotVersion()+".stable")
}

// GodotIOSTemplate returns the installed iOS export template.
func (c Config) GodotIOSTemplate() string {
	return filepath.Join(c.GodotTemplates(), "ios.zip")
}

// GodotRecord returns the install record.
func (c Config) GodotRecord() string {
	return filepath.Join(c.GodotEditorRoot(), "install.json")
}

// GodotVersion returns the pinned Godot release.
func (c Config) GodotVersion() string {
	return c.Lock.Idev.Games.Godot.Version
}

// GodotEditorArchive returns the pinned editor for the host architecture.
func (c Config) GodotEditorArchive(arch string) (GodotArchivePin, bool) {
	pin, ok := c.Lock.Idev.Games.Godot.Editor[godotArch(arch)]
	return pin, ok
}

// GodotTemplatesArchive returns the pinned export template archive.
func (c Config) GodotTemplatesArchive() GodotArchivePin {
	return c.Lock.Idev.Games.Godot.Templates
}

func godotArch(arch string) string {
	switch arch {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "arm64"
	}
	return arch
}

func validateGames(pin GamesPin) error {
	if pin.Godot.Version == "" {
		return fmt.Errorf("lock: Godot version is empty")
	}
	for _, arch := range []string{"x86_64", "arm64"} {
		archive, ok := pin.Godot.Editor[arch]
		if !ok || archive.URL == "" || !validSHA256(archive.SHA256) {
			return fmt.Errorf("lock: Godot %s editor is not pinned by URL and SHA-256", arch)
		}
	}
	if pin.Godot.Templates.URL == "" || !validSHA256(pin.Godot.Templates.SHA256) {
		return fmt.Errorf("lock: Godot export templates are not pinned by URL and SHA-256")
	}
	return nil
}
