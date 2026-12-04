package xcodetools

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

func ensurePayload(ctx context.Context, cfg config.Config, spec Spec, force bool, stdout io.Writer) (bool, error) {
	marker := filepath.Join(spec.Payload, ".idev-payload-version")
	if !force {
		if data, err := os.ReadFile(marker); err == nil && string(data) == spec.PayloadVersion {
			if payloadReady(spec.Payload) {
				return false, nil
			}
		}
	}
	if spec.Component.URL == "" || spec.Component.SHA256 == "" {
		return false, fmt.Errorf("release: xcode-tools component is missing from the manifest")
	}
	if _, err := release.Fetch(ctx, cfg.Sources.Release.Manifest, spec.Component, spec.Payload,
		cfg.Path("cache", "downloads")); err != nil {
		return false, err
	}
	if !payloadReady(spec.Payload) {
		return false, ErrPayloadMissing
	}
	if err := os.WriteFile(marker, []byte(spec.PayloadVersion), 0644); err != nil {
		return false, err
	}
	return true, nil
}

func payloadReady(payload string) bool {
	scripts := []string{
		filepath.Join(payload, "carthage", "install.sh"),
		filepath.Join(payload, "xcodegen", "install.sh"),
		filepath.Join(payload, "tuist", "install.sh"),
	}
	for _, script := range scripts {
		if !config.IsFile(script) {
			return false
		}
		if err := os.Chmod(script, 0755); err != nil {
			return false
		}
	}
	return true
}
