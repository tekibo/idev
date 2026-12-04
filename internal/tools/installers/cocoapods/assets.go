package cocoapods

import (
	"embed"
	"os"
	"path/filepath"
)

//go:embed linux.rb
var linuxHook []byte

//go:embed node-linux.js
var nodeHook []byte

//go:embed shims
var shimFS embed.FS

// writeAssets installs the Linux hooks and shims. They are rewritten on every
// install so a moved or updated layer always points at its own tree.
func writeAssets(spec Spec) error {
	if err := os.MkdirAll(spec.Hooks, 0755); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(spec.Hooks, "linux.rb"), linuxHook, 0644); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(spec.Hooks, "node-linux.js"), nodeHook, 0644); err != nil {
		return err
	}
	if err := os.MkdirAll(spec.Shims, 0755); err != nil {
		return err
	}
	entries, err := shimFS.ReadDir("shims")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := shimFS.ReadFile(filepath.Join("shims", entry.Name()))
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(spec.Shims, entry.Name()), data, 0755); err != nil {
			return err
		}
	}
	return nil
}

func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.WriteFile(path, data, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
