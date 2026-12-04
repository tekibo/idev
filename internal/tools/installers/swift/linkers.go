package swift

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// The Swift 6.4.2 tarball ships a plain ld64.lld symlink. Xcode passes
// -fatal_warnings, which turns LLD's iOS-platform warning into an error. The
// Docker flow wrapped the linker; native installs must apply the same repair
// without replacing Swift or the Linux lld entry point.
const linkerWrapper = `#!/bin/sh
here=$(dirname "$(readlink -f "$0")")
root=$(cd "$here/../../../.." && pwd)
exec "$root/react-native/tools/ld64.lld" "$@"
`

// InstallLinkers writes the Darwin linker wrapper into the private toolchain.
// The base plan does not install the protected RN arm; without its linker
// payload Swift keeps the stock toolchain linker. The RN and xcode flows
// install the wrapper when the arm payload is present.
func InstallLinkers(cfg config.Config) error {
	tool := cfg.Path("react-native", "tools", "ld64.lld")
	if !config.IsExec(tool) {
		return nil
	}
	target := filepath.Join(cfg.SwiftBin(), "ld64.lld")
	if current, err := os.ReadFile(target); err == nil && string(current) == linkerWrapper {
		return nil
	}
	// ld64.lld is a symlink to the Linux lld binary in the Swift tarball.
	// Remove it before writing; writing through the symlink would truncate
	// the real linker and break every Linux link.
	_ = os.Remove(target)
	if err := os.WriteFile(target, []byte(linkerWrapper), 0755); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	return os.Chmod(target, 0755)
}
