package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
	"github.com/tekibo/idev/internal/platform/execx"
)

// Result reports one native runtime install.
type Result struct {
	Base     string
	Arch     string
	Root     string
	Packages int
	Already  bool
	Versions map[string]string
}

// Install fetches the pinned packages and builds the private runtime.
func Install(ctx context.Context, cfg config.Config, runner execx.Runner, force bool, stdout io.Writer) (Result, error) {
	spec, err := NewSpec(cfg)
	if err != nil {
		return Result{}, err
	}
	result := Result{Base: spec.Base, Arch: spec.Arch, Root: spec.Root, Versions: map[string]string{}}
	for name, component := range spec.Components {
		result.Versions[name] = component.Version
	}
	if !force && cfg.RuntimeInstalled() {
		if err := verifySpec(spec, runner); err != nil {
			return result, fmt.Errorf("existing runtime is incomplete: %w; run with --force", err)
		}
		if err := linkComponents(spec); err != nil {
			return result, err
		}
		result.Already = true
		result.Packages = len(spec.Packages)
		return result, nil
	}
	if err := os.MkdirAll(filepath.Dir(spec.Root), 0755); err != nil {
		return result, err
	}
	staged, err := os.MkdirTemp(filepath.Dir(spec.Root), ".idev-runtime-")
	if err != nil {
		return result, err
	}
	defer func() { _ = os.RemoveAll(staged) }()
	stagedSpec := spec
	stagedSpec.Root = staged
	stagedSpec.RootFS = filepath.Join(staged, "rootfs")
	stagedSpec.Bin = filepath.Join(staged, "bin")
	stagedSpec.GitCore = filepath.Join(staged, "git-core")
	stagedSpec.Loader = filepath.Join(stagedSpec.RootFS, filepath.FromSlash(spec.LoaderRel))
	if err := os.MkdirAll(stagedSpec.RootFS, 0755); err != nil {
		return result, err
	}
	for _, pkg := range spec.Packages {
		cache := filepath.Join(spec.Cache, pkg.Name+"-"+pkg.Version+".pkg")
		if err := download.File(ctx, pkg.URL, pkg.SHA256, cache, nil); err != nil {
			return result, fmt.Errorf("runtime: %s: %w", pkg.Name, err)
		}
		if err := extractAPK(cache, stagedSpec.RootFS); err != nil {
			return result, err
		}
		result.Packages++
	}
	if err := writeReport(stagedSpec); err != nil {
		return result, err
	}
	if err := writeWrappers(stagedSpec); err != nil {
		return result, err
	}
	if err := verifySpec(stagedSpec, runner); err != nil {
		return result, err
	}
	if err := swapRoot(spec.Root, staged); err != nil {
		return result, err
	}
	if err := linkComponents(spec); err != nil {
		return result, err
	}
	if stdout != nil {
		fmt.Fprintf(stdout, "runtime: %s %s, %d packages\n", spec.Base, spec.Arch, result.Packages)
	}
	return result, nil
}

func swapRoot(root, staged string) error {
	backup := root + ".old"
	_ = os.RemoveAll(backup)
	if _, err := os.Stat(root); err == nil {
		if err := os.Rename(root, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(staged, root); err != nil {
		_ = os.Rename(backup, root)
		return err
	}
	return os.RemoveAll(backup)
}

func writeReport(spec Spec) error {
	report := Report{
		Schema: 1, Base: spec.Base, Arch: spec.Arch, Loader: spec.LoaderRel,
		Packages: spec.Packages, Components: spec.Components,
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(spec.Root, "runtime.json"), append(data, '\n'), 0644)
}
