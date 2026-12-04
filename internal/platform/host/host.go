// Package host probes host-provided tools and records provider selection.
package host

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Sources.
const (
	SourceHost    = "host"
	SourcePrivate = "private"
	SourceMissing = "missing"
)

// Provider is the selected source for one component.
type Provider struct {
	Source  string `json:"source"`
	Path    string `json:"path,omitempty"`
	Version string `json:"version,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// State is the persisted provider selection.
type State struct {
	Schema    int                 `json:"schema"`
	Providers map[string]Provider `json:"providers"`
}

// Get returns the provider for a component, private by default.
func (s State) Get(id string) Provider {
	if provider, ok := s.Providers[id]; ok && provider.Source != "" {
		return provider
	}
	return Provider{Source: SourcePrivate}
}

// Host reports whether the component uses a host tool.
func (s State) Host(id string) bool {
	return s.Get(id).Source == SourceHost
}

// Load reads a provider file. A missing file is an empty private state.
func Load(path string) State {
	data, err := os.ReadFile(path)
	if err != nil {
		return State{Schema: 1, Providers: map[string]Provider{}}
	}
	var state State
	if json.Unmarshal(data, &state) != nil || state.Providers == nil {
		return State{Schema: 1, Providers: map[string]Provider{}}
	}
	if state.Schema == 0 {
		state.Schema = 1
	}
	return state
}

// Save writes the provider file atomically.
func Save(path string, state State) error {
	if state.Schema == 0 {
		state.Schema = 1
	}
	if state.Providers == nil {
		state.Providers = map[string]Provider{}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
