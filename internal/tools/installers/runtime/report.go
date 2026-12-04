package runtime

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tekibo/idev/internal/platform/config"
)

// Report is the installed runtime manifest.
type Report struct {
	Schema     int                                `json:"schema"`
	Base       string                             `json:"base"`
	Arch       string                             `json:"arch"`
	Loader     string                             `json:"loader"`
	Packages   []config.RuntimePackage            `json:"packages"`
	Components map[string]config.RuntimeComponent `json:"components"`
}

// LoadReport reads the installed runtime manifest.
func LoadReport(cfg config.Config) (Report, error) {
	data, err := os.ReadFile(cfg.RuntimeStatePath())
	if err != nil {
		return Report{}, err
	}
	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return Report{}, err
	}
	if report.Schema != 1 || report.Base == "" || report.Arch == "" {
		return Report{}, fmt.Errorf("runtime: invalid manifest at %s", cfg.RuntimeStatePath())
	}
	return report, nil
}
