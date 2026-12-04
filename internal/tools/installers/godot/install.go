package godot

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/download"
)

// Result reports one Godot install.
type Result struct {
	Version   string `json:"version"`
	Root      string `json:"root"`
	Editor    string `json:"editor"`
	Templates string `json:"templates"`
	Already   bool   `json:"already"`
}

// Install downloads the pinned editor and iOS export template into $IDEV_HOME.
// The 1.2 GB template archive is not kept: only templates/ios.zip is extracted.
func Install(ctx context.Context, cfg config.Config, force bool, stdout io.Writer) (Result, error) {
	spec, err := ForArch(cfg, HostArch())
	if err != nil {
		return Result{}, err
	}
	result := Result{Version: spec.Version, Root: spec.Root, Editor: spec.Editor, Templates: spec.Templates}
	if !force && Verify(cfg) == nil {
		result.Already = true
		return result, nil
	}
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return result, err
	}
	if force {
		_ = os.RemoveAll(spec.Root)
		if err := os.MkdirAll(spec.Root, 0755); err != nil {
			return result, err
		}
	}
	if err := installEditor(ctx, spec, stdout); err != nil {
		return result, err
	}
	if err := installTemplate(ctx, spec, stdout); err != nil {
		return result, err
	}
	if err := writeRecord(spec); err != nil {
		return result, err
	}
	if err := Verify(cfg); err != nil {
		return result, fmt.Errorf("%w: %s", err, spec.Editor)
	}
	return result, nil
}

func installEditor(ctx context.Context, spec Spec, stdout io.Writer) error {
	archive := filepath.Join(spec.Cache, filepath.Base(spec.EditorPin.URL))
	if err := download.File(ctx, spec.EditorPin.URL, spec.EditorPin.SHA256, archive, download.Log(stdout, "godot editor")); err != nil {
		return fmt.Errorf("godot: %w", err)
	}
	if err := checkSHA512(archive, spec.EditorPin.SHA512); err != nil {
		return err
	}
	if err := os.MkdirAll(spec.Root, 0755); err != nil {
		return err
	}
	if err := extractEditor(archive, spec.Root); err != nil {
		return err
	}
	if err := os.Chmod(spec.Editor, 0755); err != nil {
		return fmt.Errorf("godot: make the editor executable: %w", err)
	}
	return nil
}

func installTemplate(ctx context.Context, spec Spec, stdout io.Writer) error {
	archive := filepath.Join(spec.Cache, filepath.Base(spec.Template.URL))
	if err := download.File(ctx, spec.Template.URL, spec.Template.SHA256, archive, download.Log(stdout, "godot templates")); err != nil {
		return fmt.Errorf("godot: %w", err)
	}
	if err := checkSHA512(archive, spec.Template.SHA512); err != nil {
		return err
	}
	if err := os.MkdirAll(spec.Templates, 0755); err != nil {
		return err
	}
	if err := extractTemplate(archive, spec.Templates); err != nil {
		return err
	}
	// Keep the shared download cache bounded: the template archive is 1.2 GB
	// and only ios.zip is needed after extraction.
	if err := os.Remove(archive); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
