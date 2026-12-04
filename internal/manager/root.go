package manager

import "github.com/tekibo/idev/internal/platform/config"

// RequireRoot fails closed when an explicitly configured IDEV_HOME is absent.
func RequireRoot() error {
	return config.Load().RequireMounted()
}
