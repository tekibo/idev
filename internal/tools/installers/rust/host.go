package rust

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// InstallHost links an adequate host Rust toolchain into the private layout.
// Nothing is downloaded and the host rustup/toolchain is never mutated.
func InstallHost(cfg config.Config, rustcPath string) (Result, error) {
	if err := os.MkdirAll(cfg.CargoBinDir(), 0755); err != nil {
		return Result{}, err
	}
	targets := map[string]string{"rustc": rustcPath}
	for _, name := range []string{"cargo", "rustup"} {
		target := filepath.Join(filepath.Dir(rustcPath), name)
		if _, err := os.Stat(target); err != nil {
			target, err = execx.LookPath(name)
			if err != nil {
				continue
			}
		}
		targets[name] = target
	}
	for name, target := range targets {
		link := filepath.Join(cfg.CargoBinDir(), name)
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			return Result{}, err
		}
	}
	if err := EnsureLinks(cfg); err != nil {
		return Result{}, err
	}
	return Result{Version: "host", Root: cfg.RustRoot(), Targets: cfg.RustTargets(), Already: true}, nil
}
