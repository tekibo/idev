package config

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// UsbmuxdSocketAddress returns the libusbmuxd address for the private socket.
// The host daemon's default socket is used when neither the environment nor a
// private socket exists; idev never starts a daemon on its own.
func (c Config) UsbmuxdSocketAddress() string {
	if value := os.Getenv("USBMUXD_SOCKET_ADDRESS"); value != "" {
		return value
	}
	if value := os.Getenv("IDEV_USBMUXD_SOCKET"); value != "" {
		return normaliseSocketAddress(value)
	}
	if path := c.RuntimeSocket(); IsFile(path) && unixSocketLive(path) {
		return "UNIX:" + path
	}
	return ""
}

func unixSocketLive(path string) bool {
	conn, err := net.DialTimeout("unix", path, 250*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// SocketLive reports whether a UNIX socket accepts connections.
func SocketLive(path string) bool {
	return unixSocketLive(path)
}

func normaliseSocketAddress(value string) string {
	if strings.HasPrefix(value, "UNIX:") || strings.Contains(value, ":") {
		return value
	}
	if filepath.IsAbs(value) {
		return "UNIX:" + value
	}
	return value
}

// NativeEnv is the private native-runtime environment.
func (c Config) NativeEnv() []string {
	return c.NativeEnvWith(nil)
}

// NativeEnvWith is NativeEnv with caller overrides.
func (c Config) NativeEnvWith(extra map[string]string) []string {
	overrides := map[string]string{
		"IDEV_HOME": c.Home,
		"PATH": strings.Join([]string{
			c.RuntimeBin(), c.Path("bin"), os.Getenv("PATH"),
		}, string(os.PathListSeparator)),
	}
	if socket := c.UsbmuxdSocketAddress(); socket != "" {
		overrides["USBMUXD_SOCKET_ADDRESS"] = socket
	}
	for key, value := range extra {
		overrides[key] = value
	}
	return EnvWith(overrides)
}
