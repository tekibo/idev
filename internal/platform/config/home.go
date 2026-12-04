package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateHome rejects an IDEV_HOME that points at a system location.
func ValidateHome(home string) error {
	if home == "" {
		return errors.New("home is empty")
	}
	clean := filepath.Clean(home)
	if !filepath.IsAbs(clean) {
		return fmt.Errorf("home %q is not absolute", home)
	}
	if clean == "/" {
		return errors.New("home must not be /")
	}
	for _, root := range []string{
		"/bin", "/boot", "/dev", "/etc", "/lib", "/lib64", "/opt",
		"/proc", "/root", "/run", "/sbin", "/srv", "/sys", "/usr", "/var",
	} {
		if clean == root {
			return fmt.Errorf("home %q is a system root", clean)
		}
	}
	for _, root := range []string{
		"/bin", "/boot", "/dev", "/etc", "/lib", "/lib64",
		"/proc", "/run", "/sbin", "/sys", "/usr", "/var",
	} {
		if strings.HasPrefix(clean, root+"/") {
			return fmt.Errorf("home %q is under the system root %s", clean, root)
		}
	}
	return nil
}

// RequireMounted fails closed when an explicitly configured IDEV_HOME is
// absent. An unset IDEV_HOME keeps the fresh-install path, where setup creates
// the default root.
func (c Config) RequireMounted() error {
	if c.HomeErr != nil {
		return c.HomeErr
	}
	if !c.HomeSet {
		return nil
	}
	info, err := os.Stat(c.Home)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("private root is missing: mount the idev volume at %s", c.Home)
	}
	return nil
}
