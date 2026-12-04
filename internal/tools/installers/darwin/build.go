package darwin

import (
	"fmt"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
	"io"
	"os"
	"path/filepath"
)

func buildActool(cfg config.Config, runner execx.Runner, payload string, force bool, stdout, stderr io.Writer) (string, error) {
	return buildProduct(cfg, runner, filepath.Join(payload, "darwin-tools"), "actool", nil, force, stdout, stderr)
}

func buildOAM(cfg config.Config, runner execx.Runner, payload string, force bool, stdout, stderr io.Writer) (string, error) {
	patch := filepath.Join(payload, "patches", "OpenAppleMacros-backticked-state.patch")
	if err := applyPatch(cfg, runner, filepath.Join(payload, "oam"), patch); err != nil {
		return "", err
	}
	return buildProduct(cfg, runner, filepath.Join(payload, "oam"), "OpenAppleMacrosServer", []string{"--build-system", "native", "--static-swift-stdlib"}, force, stdout, stderr)
}

// applyPatch applies the backticked-@State fix once. The payload is not a git
// checkout, so git apply works directly on the tree.
func applyPatch(cfg config.Config, runner execx.Runner, dir, patch string) error {
	if !config.IsFile(patch) {
		return fmt.Errorf("%w: %s", ErrPayloadMissing, patch)
	}
	git, ok := cfg.FindBinary("git")
	if !ok {
		return fmt.Errorf("OAM patch: private git is missing; run idev setup --runtime")
	}
	check := execx.Command{Name: git, Args: []string{"apply", "--reverse", "--check", patch}, Dir: dir, Env: cfg.BaseEnv()}
	if err := runner.Run(check); err == nil {
		return nil
	}
	return runner.Run(execx.Command{Name: git, Args: []string{"apply", patch}, Dir: dir, Env: cfg.BaseEnv()})
}

func buildProduct(cfg config.Config, runner execx.Runner, dir, product string, extra []string, force bool, stdout, stderr io.Writer) (string, error) {
	swift := filepath.Join(cfg.SwiftBin(), "swift")
	if !config.IsExec(swift) {
		return "", ErrSwiftMissing
	}
	if force {
		if err := os.RemoveAll(filepath.Join(dir, ".build")); err != nil {
			return "", err
		}
	}
	args := []string{"build", "-c", "release"}
	args = append(args, extra...)
	args = append(args, "--product", product)
	if err := runner.Run(execx.Command{
		Name:   swift,
		Args:   args,
		Dir:    dir,
		Env:    installutil.SwiftEnv(cfg, nil),
		Stdout: stdout,
		Stderr: stderr,
	}); err != nil {
		return "", err
	}
	binary := filepath.Join(dir, ".build", "release", product)
	if !config.IsFile(binary) {
		return "", fmt.Errorf("%w: %s", ErrToolMissing, binary)
	}
	return binary, nil
}
