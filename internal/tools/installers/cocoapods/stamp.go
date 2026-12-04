package cocoapods

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

func stampPath(spec Spec) string {
	return filepath.Join(spec.Root, "stamp")
}

func stampValue(spec Spec) string {
	sum := sha256.Sum256([]byte(gemsLock))
	return fmt.Sprintf("ruby %s, gems %x", spec.RubyVersion, sum[:8])
}

func stampCurrent(spec Spec) bool {
	data, err := os.ReadFile(stampPath(spec))
	if err != nil {
		return false
	}
	return string(data) == stampValue(spec)
}

func writeStamp(spec Spec) error {
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return err
	}
	return os.WriteFile(stampPath(spec), []byte(stampValue(spec)), 0644)
}
