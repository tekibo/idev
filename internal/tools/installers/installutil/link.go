package installutil

import (
	"os"
	"path/filepath"
)

// RelLink replaces link with a relative symlink to target. A relative link
// keeps resolving after the private root moves.
func RelLink(link, target string) error {
	relative, err := filepath.Rel(filepath.Dir(link), target)
	if err != nil {
		return err
	}
	if current, err := os.Readlink(link); err == nil && current == relative {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		return err
	}
	if err := os.Remove(link); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Symlink(relative, link)
}

// RelLinkTarget returns the relative target a RelLink call would write.
func RelLinkTarget(link, target string) (string, error) {
	return filepath.Rel(filepath.Dir(link), target)
}
