package runtime

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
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

// RepairLinks rewrites the self-relative runtime wrapper links.
func RepairLinks(cfg config.Config) (bool, error) {
	if !cfg.RuntimeInstalled() {
		return false, nil
	}
	spec, err := NewSpec(cfg)
	if err != nil {
		return false, err
	}
	return true, linkComponents(spec)
}
