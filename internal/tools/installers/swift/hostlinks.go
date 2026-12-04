package swift

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

// The Swift driver asks the host linker for the C runtime by bare file name.
// lld does not search -L for those names, so the wrapper resolves the bundled
// glibc/GCC start files before it execs the toolchain's lld.
const hostLinkerTemplate = `#!/bin/sh
# idev private host linker: lld with the bundled glibc development objects.
set -eu
self=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(dirname -- "$self")
lib="$root/lib/glibc/usr/lib/@MULTI@"
gcc="$root/lib/glibc/usr/lib/gcc/@MULTI@/@GCC@"
lld="$root/toolchains/swift-@VERSION@/usr/bin/lld"
[ -x "$lld" ] || { echo "idev: private lld missing at $lld" >&2; exit 1; }
quote() { printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"; }
out=
for arg in "$@"; do
    case "$arg" in
        crt1.o|crti.o|crtn.o|Scrt1.o|Mcrt1.o|gcrt1.o|rcrt1.o|grcrt1.o)
            arg="$lib/$arg" ;;
        crtbegin.o|crtbeginS.o|crtbeginT.o|crtend.o|crtendS.o)
            arg="$gcc/$arg" ;;
    esac
    out="$out $(quote "$arg")"
done
eval "set -- $out"
exec "$lld" -flavor gnu "$@"
`

// InstallHostLinks exposes the private C compiler and linker names host build
// systems expect (cc, c++, ld) without any system development package.
func InstallHostLinks(cfg config.Config) error {
	for name, target := range map[string]string{
		"cc":  filepath.Join(cfg.SwiftBin(), "clang"),
		"c++": filepath.Join(cfg.SwiftBin(), "clang++"),
	} {
		if !config.IsExec(target) {
			return fmt.Errorf("private %s is missing at %s", name, target)
		}
		if err := installutil.RelLink(cfg.Path("bin", name), target); err != nil {
			return err
		}
	}
	path := cfg.Path("bin", "ld")
	content := hostLinker(cfg)
	if current, err := os.ReadFile(path); err == nil && string(current) == content {
		return nil
	}
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		return err
	}
	return os.Chmod(path, 0755)
}

func hostLinker(cfg config.Config) string {
	replacer := strings.NewReplacer(
		"@MULTI@", cfg.GlibcMultiarch(),
		"@GCC@", cfg.GlibcGCCVersion(),
		"@VERSION@", cfg.Sources.Swift.Version,
	)
	return replacer.Replace(hostLinkerTemplate)
}
