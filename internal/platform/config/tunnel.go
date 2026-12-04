package config

import "os"

// TunneldAddress returns the endpoint probed for a shared tunneld.
// The manager never starts it; the userspace transport is the default.
func (c Config) TunneldAddress() string {
	if value := os.Getenv("IDEV_TUNNELD"); value != "" {
		return value
	}
	return "127.0.0.1:49151"
}
