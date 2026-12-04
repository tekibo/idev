package godot

import (
	"archive/zip"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractEditor unpacks the release zip under root and marks the editor
// self-contained (._sc_), so settings and templates stay under root.
func extractEditor(archive, root string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	for _, file := range reader.File {
		name := filepath.ToSlash(filepath.Clean(file.Name))
		if name == "." || name == "" || strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		target := filepath.Join(root, filepath.FromSlash(name))
		if !inside(root, target) {
			return fmt.Errorf("godot: editor archive path escapes root: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := writeEntry(file, target, 0755); err != nil {
			return err
		}
	}
	marker := filepath.Join(root, "._sc_")
	file, err := os.OpenFile(marker, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	return file.Close()
}

// extractTemplate writes only templates/ios.zip and version.txt from the tpz.
func extractTemplate(archive, templates string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	wanted := map[string]bool{"templates/ios.zip": true, "templates/version.txt": true}
	found := false
	for _, file := range reader.File {
		if !wanted[file.Name] {
			continue
		}
		target := filepath.Join(templates, filepath.Base(file.Name))
		if err := writeEntry(file, target, 0644); err != nil {
			return err
		}
		found = found || file.Name == "templates/ios.zip"
	}
	if !found {
		return fmt.Errorf("godot: the template archive has no templates/ios.zip")
	}
	return nil
}

func writeEntry(file *zip.File, target string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	input, err := file.Open()
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func inside(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	return path == root || strings.HasPrefix(path, root+string(os.PathSeparator))
}

// checkSHA512 verifies the release's SHA512-SUMS value when it is pinned.
func checkSHA512(path, expected string) error {
	if expected == "" {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	hash := sha512.New()
	if _, err := io.Copy(hash, file); err != nil {
		return err
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("godot: SHA-512 mismatch for %s", filepath.Base(path))
	}
	return nil
}
