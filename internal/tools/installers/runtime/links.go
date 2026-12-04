package runtime

import (
	"os"
	"path/filepath"
)

func linkComponents(spec Spec) error {
	bin := filepath.Join(filepath.Dir(spec.Root), "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		return err
	}
	for name := range spec.ComponentBins() {
		link := filepath.Join(bin, name)
		target := filepath.Join("..", "runtime", "bin", name)
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			return err
		}
	}
	return nil
}
