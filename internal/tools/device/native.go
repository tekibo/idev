package device

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/xtool"
)

func (c *Client) nativeDevices() ([]xtool.Device, error) {
	path := c.Config.Path("bin", "idevice_id")
	if !config.IsExec(path) {
		return nil, ErrNoDeviceTool
	}
	if c.Config.UsbmuxdSocketAddress() == "" && !config.IsFile("/var/run/usbmuxd") {
		return nil, fmt.Errorf("no usbmuxd socket at /var/run/usbmuxd; " +
			"start the host daemon, set USBMUXD_SOCKET_ADDRESS, or run idev runtime usbmuxd")
	}
	output, err := c.Runner.Output(execx.Command{Name: path, Args: []string{"-l"}, Env: c.Config.NativeEnv()})
	if err != nil {
		return nil, fmt.Errorf("usbmuxd device list: %w", err)
	}
	devices := []xtool.Device{}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		udid := strings.TrimSpace(line)
		if udid == "" {
			continue
		}
		devices = append(devices, xtool.Device{
			Name: c.nativeName(udid), Connection: "USB", UDID: udid,
		})
	}
	return devices, nil
}

func (c *Client) nativeName(udid string) string {
	path := c.Config.Path("bin", "ideviceinfo")
	if !config.IsExec(path) {
		return "iOS device"
	}
	output, err := c.Runner.Output(execx.Command{
		Name: path, Args: []string{"-u", udid, "-k", "DeviceName"}, Env: c.Config.NativeEnv(),
	})
	if err != nil {
		return "iOS device"
	}
	name := strings.TrimSpace(string(output))
	if name == "" {
		return "iOS device"
	}
	return name
}

func (c *Client) pymobileDevices() ([]xtool.Device, error) {
	pmd, ok := c.pymobile()
	if !ok {
		return nil, ErrNoDeviceTool
	}
	output, err := c.Runner.Output(execx.Command{Name: pmd, Args: []string{"usbmux", "list"}})
	if err != nil {
		return nil, err
	}
	var items []map[string]any
	if err := json.Unmarshal(output, &items); err != nil {
		return nil, fmt.Errorf("pymobiledevice3 returned no device list")
	}
	devices := make([]xtool.Device, 0, len(items))
	for _, item := range items {
		udid := stringField(item, "UniqueDeviceID", "udid", "SerialNumber")
		if udid == "" {
			continue
		}
		name := stringField(item, "DeviceName", "device_name")
		if name == "" {
			name = "iOS device"
		}
		connection := stringField(item, "ConnectionType", "connection_type")
		if connection == "" {
			connection = "USB"
		}
		devices = append(devices, xtool.Device{Name: name, Connection: connection, UDID: udid})
	}
	return devices, nil
}

func stringField(item map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := item[key].(string); ok {
			return value
		}
	}
	return ""
}
