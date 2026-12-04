package manager

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/tekibo/idev/internal/tools/xtool"
)

// SDKOptions selects one SDK operation.
type SDKOptions struct {
	XIP  string `json:"xip,omitempty"`
	Out  string `json:"out,omitempty"`
	Arch string `json:"arch,omitempty"`
	Slim bool   `json:"slim"`
}

// SDKStatus is the parsed SDK state plus redacted raw output.
type SDKStatus struct {
	Installed     bool     `json:"installed"`
	Version       string   `json:"version,omitempty"`
	Flavor        string   `json:"flavor,omitempty"`
	Path          string   `json:"path,omitempty"`
	Stamp         string   `json:"stamp,omitempty"`
	ExpectedStamp string   `json:"expected_stamp,omitempty"`
	Current       bool     `json:"current"`
	Platforms     []string `json:"platforms,omitempty"`
	Missing       []string `json:"missing_platforms,omitempty"`
	Raw           string   `json:"raw"`
	Parsed        bool     `json:"parsed"`
}

var sdkVersion = regexp.MustCompile(`\d+\.\d+(\.\d+)?`)

// SDKStatus reads and parses xtool sdk status.
func (a *App) SDKStatus() (SDKStatus, error) {
	client := a.Xtool
	if !client.Available() && a.Config.MultiPlatformXtoolReady() {
		client = xtool.NewWithRunner(a.Config, a.Runner)
		client.Path = a.Config.MultiPlatformXtoolBin()
	}
	if !client.Available() {
		return SDKStatus{}, fmt.Errorf("xtool not found; run idev setup")
	}
	var stdout, stderr bytes.Buffer
	if err := client.SDKStatus(&stdout, &stderr); err != nil {
		return SDKStatus{}, err
	}
	raw := stdout.String()
	if raw == "" {
		raw = stderr.String()
	}
	raw = RedactText(raw)
	status := SDKStatus{Raw: raw}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "installed") && !strings.Contains(lower, "not installed") {
		status.Installed = true
		status.Parsed = true
	}
	status.Path = xtool.ParseSDKPath(raw)
	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch {
		case strings.EqualFold(strings.TrimSpace(key), "Flavor"):
			status.Flavor = strings.TrimSpace(value)
		case strings.EqualFold(strings.TrimSpace(key), "Version"):
			version := strings.TrimSpace(value)
			if strings.HasPrefix(version, "epoch=") {
				status.Stamp = version
			} else {
				status.Version = sdkVersion.FindString(version)
			}
		}
	}
	if status.Version != "" || status.Path != "" || status.Stamp != "" {
		status.Parsed = true
	}
	a.fillSDKState(&status)
	return status, nil
}

func (a *App) fillSDKState(status *SDKStatus) {
	cfg := a.Config
	status.ExpectedStamp = cfg.MultiPlatform().SDKStamp
	if root := cfg.SDKRoot(); root != "" {
		status.Path = root
	}
	status.Stamp = cfg.SDKStamp()
	status.Platforms = cfg.SDKPlatforms()
	status.Missing = cfg.SDKMissingPlatforms()
	status.Current = cfg.SDKMultiPlatformCurrent()
	if status.Stamp != "" || len(status.Platforms) > 0 {
		status.Installed = true
		status.Parsed = true
	}
}
