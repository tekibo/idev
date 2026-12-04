package cocoapods

import (
	"os"
	"path/filepath"
)

// installHostRuby links an adequate host Ruby and gem into the private layer.
// Gems still install under $IDEV_HOME/cocoapods/gems; no Ruby is downloaded.
func installHostRuby(spec Spec) error {
	bin := filepath.Join(spec.RubyRoot, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		return err
	}
	for name, target := range map[string]string{
		"ruby": spec.HostRuby,
		"gem":  spec.HostGem,
	} {
		link := filepath.Join(bin, name)
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			return err
		}
	}
	return nil
}
