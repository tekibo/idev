package rust

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Check verifies the private toolchain and links a C probe for both iOS
// platforms with the Darwin SDK.
func Check(cfg config.Config, runner execx.Runner) error {
	if err := Verify(cfg, runner); err != nil {
		return err
	}
	if cfg.SDKRoot() == "" {
		return fmt.Errorf("%w at %s; run idev sdk install <Xcode.xip>", ErrSDK, cfg.RustDefaultSDKRoot())
	}
	if err := os.MkdirAll(cfg.Path("cache"), 0755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(cfg.Path("cache"), "rust-link-check-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()
	source := filepath.Join(work, "t.c")
	if err := os.WriteFile(source, []byte("int main(void){return 0;}\n"), 0644); err != nil {
		return err
	}
	for kind, name := range map[string]string{"sim": "aarch64-apple-ios-sim-cc", "device": "aarch64-apple-ios-cc"} {
		output := filepath.Join(work, "t-"+kind)
		var stderr bytes.Buffer
		err := runner.Run(execx.Command{
			Name: cfg.Path("rust", "payload", name), Args: []string{source, "-o", output},
			Env:    cfg.RustEnvWith(map[string]string{"IOS_ENV_TARGET": kind}),
			Stdout: &bytes.Buffer{}, Stderr: &stderr,
		})
		if err != nil {
			return fmt.Errorf("%w: %s link failed: %s", ErrToolchain, kind, strings.TrimSpace(stderr.String()))
		}
	}
	return nil
}
