package authstate

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Tree records the hash of one copied directory or file.
type Tree struct {
	SHA256 string `json:"sha256"`
	Files  int    `json:"files"`
	Bytes  int64  `json:"bytes"`
}

// Status is the account snapshot recorded during a migration.
type Status struct {
	Available bool   `json:"available"`
	SignedIn  bool   `json:"signed_in"`
	Account   string `json:"account,omitempty"`
	Team      string `json:"team,omitempty"`
	Expiry    string `json:"expiry,omitempty"`
	Parsed    bool   `json:"parsed"`
}

// Manifest records the migration and the hashes that must not change.
type Manifest struct {
	Version     int      `json:"version"`
	Mode        string   `json:"mode"`
	MigratedAt  string   `json:"migrated_at"`
	ConfirmedAt string   `json:"confirmed_at,omitempty"`
	Pending     bool     `json:"pending,omitempty"`
	Backup      string   `json:"backup,omitempty"`
	Xtool       Tree     `json:"xtool"`
	Pymobile    Tree     `json:"pymobiledevice3"`
	Token       Tree     `json:"token,omitempty"`
	Status      Status   `json:"status,omitempty"`
	Links       []string `json:"links"`
}

// LoadManifest reads the auth manifest.
func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Manifest{}, ErrNoManifest
		}
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, err
	}
	if manifest.Version != 1 || manifest.Mode == "" {
		return Manifest{}, errors.New("auth state: unsupported manifest")
	}
	return manifest, nil
}

// SaveManifest writes the auth manifest atomically with private permissions.
func SaveManifest(path string, manifest Manifest) error {
	manifest.Version = 1
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".auth-*.json")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Chmod(0600); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
