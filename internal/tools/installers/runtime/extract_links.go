package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func writePackageLink(dest, target, link string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	resolved, err := packageLinkTarget(dest, target, link)
	if err != nil {
		return err
	}
	_ = os.Remove(target)
	return os.Symlink(resolved, target)
}

func packageLinkTarget(dest, target, link string) (string, error) {
	if filepath.IsAbs(link) {
		absolute := filepath.Join(dest, strings.TrimPrefix(filepath.ToSlash(link), "/"))
		if !inside(dest, absolute) {
			return "", fmt.Errorf("runtime: symlink escapes root: %s", link)
		}
		return filepath.Rel(filepath.Dir(target), absolute)
	}
	resolved := filepath.Join(filepath.Dir(target), filepath.FromSlash(link))
	if !inside(dest, resolved) {
		return "", fmt.Errorf("runtime: symlink escapes root: %s", link)
	}
	return link, nil
}

func writePackageHardlink(dest, target, link string) error {
	source, err := packageTarget(dest, strings.TrimPrefix(filepath.ToSlash(link), "./"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	_ = os.Remove(target)
	return os.Link(source, target)
}

func inside(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	return path == root || strings.HasPrefix(path, root+string(os.PathSeparator))
}
