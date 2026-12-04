package rust

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

var wrapperNames = []string{"rustup", "cargo", "rustc"}

// EnsureLinks writes the manager wrappers that pin RUSTUP_HOME and CARGO_HOME.
func EnsureLinks(cfg config.Config) error {
	if err := os.MkdirAll(cfg.Path("bin"), 0755); err != nil {
		return err
	}
	for _, name := range wrapperNames {
		if err := writeWrapper(cfg.RustWrapper(name), name); err != nil {
			return err
		}
	}
	return nil
}

func writeWrapper(path, name string) error {
	body := "#!/bin/sh\n" +
		"root=$(CDPATH= cd -P \"$(dirname \"$0\")/..\" && pwd)\n" +
		"export RUSTUP_HOME=\"$root/rust/rustup\"\n" +
		"export CARGO_HOME=\"$root/rust/cargo\"\n" +
		"exec \"$CARGO_HOME/bin/" + name + "\" \"$@\"\n"
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(body), 0755); err != nil {
		return fmt.Errorf("rust: write %s: %w", filepath.Base(path), err)
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	return nil
}
