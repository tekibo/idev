package swift

import (
	"context"
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// installCompat downloads the release's non-glibc library set next to the
// toolchain. Swift itself ships libswift*; ncurses, sqlite3, libcurl, libxml2
// and the transport libraries are not part of the tarball and are not in the
// host floor.
func installCompat(ctx context.Context, cfg config.Config, spec Spec) error {
	if spec.Compat.URL == "" || spec.Compat.SHA256 == "" {
		return fmt.Errorf("release: swift-compat-%s is not pinned", spec.Arch)
	}
	_, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, spec.Compat, spec.CompatRoot,
		cfg.Path("cache", "downloads"))
	if err != nil {
		return fmt.Errorf("swift compat: %w", err)
	}
	return nil
}
