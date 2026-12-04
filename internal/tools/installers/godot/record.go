package godot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tekibo/idev/internal/platform/config"
)

// Record is the installed Godot release record.
type Record struct {
	Version     string `json:"version"`
	InstalledAt string `json:"installed_at"`
	Editor      string `json:"editor_url"`
	EditorSHA   string `json:"editor_sha256"`
	EditorS512  string `json:"editor_sha512"`
	Template    string `json:"templates_url"`
	TemplateSHA string `json:"templates_sha256"`
	Template512 string `json:"templates_sha512"`
}

func writeRecord(spec Spec) error {
	record := Record{
		Version:     spec.Version,
		InstalledAt: time.Now().UTC().Format(time.RFC3339),
		Editor:      spec.EditorPin.URL,
		EditorSHA:   spec.EditorPin.SHA256,
		EditorS512:  spec.EditorPin.SHA512,
		Template:    spec.Template.URL,
		TemplateSHA: spec.Template.SHA256,
		Template512: spec.Template.SHA512,
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(spec.Root, "install.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return fmt.Errorf("godot: write the install record: %w", err)
	}
	return nil
}

// ReadRecord returns the installed release record.
func ReadRecord(cfg config.Config) (Record, error) {
	data, err := os.ReadFile(cfg.GodotRecord())
	if err != nil {
		return Record{}, err
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, err
	}
	return record, nil
}
