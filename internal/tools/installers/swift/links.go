package swift

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// InstallLinks exposes the private tools under $IDEV_HOME/bin with relative
// symlinks, so the link stays valid when the private root moves.
func InstallLinks(cfg config.Config) error {
	for _, name := range []string{"swift", "swiftc", "sourcekit-lsp"} {
		source := filepath.Join(cfg.SwiftBin(), name)
		if !config.IsFile(source) {
			continue
		}
		if err := installutil.RelLink(cfg.Path("bin", name), source); err != nil {
			return err
		}
	}
	if !config.IsFile(filepath.Join(cfg.SwiftBin(), "swift")) {
		return fmt.Errorf("private Swift tool missing: %s", filepath.Join(cfg.SwiftBin(), "swift"))
	}
	return nil
}
