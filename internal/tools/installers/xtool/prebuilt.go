package xtool

import (
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
)

// prebuiltEnv puts the archive's bundled runtime libraries first.
func prebuiltEnv(cfg config.Config, spec Spec) []string {
	libs := []string{spec.Root, cfg.SwiftLib(), cfg.Path("lib", "compat"), cfg.Path("lib")}
	if existing := os.Getenv("LD_LIBRARY_PATH"); existing != "" {
		libs = append(libs, existing)
	}
	return cfg.SwiftEnvWith(map[string]string{
		"LD_LIBRARY_PATH": strings.Join(libs, string(os.PathListSeparator)),
	})
}
