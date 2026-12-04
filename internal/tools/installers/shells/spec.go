// Package shells installs and inspects the private JavaScript shell CLIs.
package shells

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec is the private npm prefix install plan.
type Spec struct {
	Prefix   string            `json:"prefix"`
	Manifest string            `json:"manifest"`
	Lock     string            `json:"lock"`
	Npm      string            `json:"npm"`
	Node     string            `json:"node"`
	Cache    string            `json:"cache"`
	Versions map[string]string `json:"versions"`
}

// For returns the shell CLI install plan.
func For(cfg config.Config) Spec {
	return Spec{
		Prefix:   cfg.ShellPrefix(),
		Manifest: cfg.ShellManifest(),
		Lock:     cfg.ShellLock(),
		Npm:      cfg.NodeNpm(),
		Node:     cfg.NodeBin(),
		Cache:    cfg.ShellCache(),
		Versions: map[string]string{
			"capacitor": cfg.ShellCLIVersion("capacitor"),
			"cordova":   cfg.ShellCLIVersion("cordova"),
		},
	}
}

// Result reports one shell CLI install.
type Result struct {
	Prefix   string            `json:"prefix"`
	Versions map[string]string `json:"versions"`
	Already  bool              `json:"already"`
}

// Status reports the installed shell CLI versions.
type Status struct {
	Prefix    string            `json:"prefix"`
	Installed bool              `json:"installed"`
	CLIs      map[string]string `json:"clis,omitempty"`
	Detail    string            `json:"detail,omitempty"`
}

// binPath returns the private prefix CLI entry point.
func binPath(cfg config.Config, kind string) string {
	switch kind {
	case "capacitor":
		return CapacitorBin(cfg)
	case "cordova":
		return CordovaBin(cfg)
	}
	return ""
}

// CapacitorBin returns the private prefix Capacitor CLI.
func CapacitorBin(cfg config.Config) string {
	return cfg.Path("shells", "node_modules", "@capacitor", "cli", "bin", "capacitor")
}

// CordovaBin returns the private prefix Cordova CLI.
func CordovaBin(cfg config.Config) string {
	return cfg.Path("shells", "node_modules", "cordova", "bin", "cordova")
}

// PackageVersion reads the version from one installed npm package.
func PackageVersion(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return ""
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return ""
	}
	return pkg.Version
}

func missing(path string) error {
	return fmt.Errorf("shell CLI payload is missing at %s; run idev setup --flow shells", path)
}
