// Package config owns manager paths and environment construction.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/host"
)

// Config holds the manager paths for one run.
type Config struct {
	Home        string
	HomeSet     bool
	HomeErr     error
	Project     string
	Self        string
	SDKRootPath string
	Sources     Sources
	Lock        Lock
	SourcesErr  error
	Providers   host.State
}

// Load resolves IDEV_HOME, the project directory, and the manager binary.
func Load() Config {
	home := ""
	homeSet := false
	var homeErr error
	if value := os.Getenv("IDEV_HOME"); value != "" {
		homeSet = true
		if err := ValidateHome(value); err != nil {
			homeErr = fmt.Errorf("IDEV_HOME: %w", err)
		} else {
			home = filepath.Clean(value)
		}
	}
	if home == "" {
		if userHome, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(userHome, ".local", "share", "idev")
		}
	}
	project, _ := os.Getwd()
	if value := os.Getenv("IDEV_PROJECT"); value != "" {
		project = value
	}
	if abs, err := filepath.Abs(project); err == nil {
		project = abs
	}
	self, _ := os.Executable()
	sources, sourcesErr := LoadSources(home)
	lock, lockErr := LoadLock()
	if sourcesErr == nil {
		sourcesErr = lockErr
	}
	if sourcesErr == nil {
		sourcesErr = homeErr
	}
	return Config{
		Home:       home,
		HomeSet:    homeSet,
		HomeErr:    homeErr,
		Project:    project,
		Self:       self,
		Sources:    sources,
		Lock:       lock,
		SourcesErr: sourcesErr,
		Providers:  host.Load(filepath.Join(home, "config", "providers.json")),
	}
}

// Path joins parts under the private home.
func (c Config) Path(parts ...string) string {
	all := make([]string, 0, len(parts)+1)
	all = append(all, c.Home)
	all = append(all, parts...)
	return filepath.Join(all...)
}

// PayloadPath returns the install root for one release payload. The Rust
// payload lives beside the private toolchain and the games payload beside the
// on-demand Godot editor rather than replacing their roots.
func (c Config) PayloadPath(name string) string {
	if name == "rust" {
		return c.RustPayload()
	}
	if name == "nativescript" {
		return c.NativescriptRoot()
	}
	if name == "games" {
		return c.GamesPayload()
	}
	return c.Path(name)
}

// UserHome returns the real user home.
func UserHome() string {
	home, _ := os.UserHomeDir()
	return home
}
