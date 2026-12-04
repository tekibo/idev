package components

import (
	"github.com/tekibo/idev/internal/platform/host"
)

// EnsureProviders probes host tools and persists the selection. It is
// idempotent within one process and never writes outside $IDEV_HOME.
func (s *Service) EnsureProviders() (host.State, error) {
	if s.providersEnsured {
		return s.Config.Providers, nil
	}
	state := host.PrivateState()
	if !s.Config.PrivateMode() {
		state = host.Decide(s.Runner, s.Config.Home)
	}
	if err := host.Save(s.Config.ProviderStatePath(), state); err != nil {
		return host.State{}, err
	}
	s.Config.Providers = state
	s.providersEnsured = true
	return state, nil
}

// Provider returns the selected provider, probing the host on first use.
func (s *Service) Provider(id string) host.Provider {
	if _, err := s.EnsureProviders(); err != nil {
		return s.Config.Provider(id)
	}
	return s.Config.Provider(id)
}

// HostProvider reports whether the component should use host tools.
func (s *Service) HostProvider(id string) bool {
	return s.Provider(id).Source == host.SourceHost
}
