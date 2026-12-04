package dotnet

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// buildHook builds the startup hook and its native macOS shim.
func buildHook(cfg config.Config, spec Spec, runner execx.Runner, stdout, stderr io.Writer) error {
	hook := filepath.Join(spec.Payload, "hook")
	csproj := filepath.Join(hook, "LinuxHostHook.csproj")
	shim := filepath.Join(hook, "macshim.c")
	linuxhost := filepath.Join(spec.Root, "linuxhost")
	if err := os.MkdirAll(linuxhost, 0755); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "dotnet: startup hook")
	build := execx.Command{
		Name:   spec.Bin,
		Args:   []string{"build", csproj, "-c", "Release", "-o", linuxhost, "-nologo", "-v:q"},
		Env:    cfg.DotnetEnv(),
		Stdout: stdout,
		Stderr: stderr,
	}
	if err := runner.Run(build); err != nil {
		return fmt.Errorf("build the .NET startup hook: %w", err)
	}
	clang := filepath.Join(cfg.SwiftBin(), "clang")
	if !config.IsExec(clang) {
		return fmt.Errorf("private clang missing at %s; run idev setup --swift", clang)
	}
	compile := execx.Command{
		Name: clang,
		Args: []string{"-shared", "-fPIC", "-O2", "-Wall", "-o",
			filepath.Join(linuxhost, "libmacshim.so"), shim},
		Env:    cfg.DotnetEnv(),
		Stdout: stdout,
		Stderr: stderr,
	}
	if err := runner.Run(compile); err != nil {
		return fmt.Errorf("build libmacshim.so with private clang: %w", err)
	}
	return nil
}
