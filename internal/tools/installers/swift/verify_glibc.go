package swift

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// verifyGlibc checks the private development sysroot and host linker names.
func verifyGlibc(cfg config.Config) error {
	if !cfg.GlibcInstalled() {
		return fmt.Errorf("glibc development headers missing at %s", filepath.Join(cfg.GlibcRoot(), "usr", "include"))
	}
	multi := cfg.GlibcMultiarch()
	crt := filepath.Join(cfg.GlibcRoot(), "usr", "lib", multi, "crt1.o")
	if !config.IsFile(crt) {
		return fmt.Errorf("glibc crt object missing at %s", crt)
	}
	for _, name := range []string{"cc", "c++", "ld"} {
		if !config.IsExec(cfg.Path("bin", name)) {
			return fmt.Errorf("private host %s missing at %s", name, cfg.Path("bin", name))
		}
	}
	return nil
}
