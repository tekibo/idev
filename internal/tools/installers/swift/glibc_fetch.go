package swift

import (
	"context"
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// installGlibc downloads the private development sysroot. The sysroot carries
// the headers, crt objects and link stubs a clean host needs to compile host
// tools; the runtime libc stays the host's own.
func installGlibc(ctx context.Context, cfg config.Config, spec Spec) error {
	if spec.Glibc.URL == "" || spec.Glibc.SHA256 == "" {
		return fmt.Errorf("release: glibc-dev-%s is not pinned", spec.Arch)
	}
	_, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, spec.Glibc, spec.GlibcRoot,
		cfg.Path("cache", "downloads"))
	if err != nil {
		return fmt.Errorf("glibc development sysroot: %w", err)
	}
	return nil
}
