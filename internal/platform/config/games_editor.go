package config

import "path/filepath"

// GodotEditor returns the selected editor: host-provided when available,
// otherwise the pinned private fallback.
func (c Config) GodotEditor(arch string) string {
	if provider := c.Provider("godot"); provider.Source == "host" && provider.Path != "" {
		return provider.Path
	}
	name := "Godot_v" + c.GodotVersion() + "-stable_linux." + godotArch(arch)
	return filepath.Join(c.GodotEditorRoot(), name)
}
