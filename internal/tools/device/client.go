// Package device owns device discovery, install, and launch.
package device

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/xtool"
)

// Client owns device discovery, install, and launch.
type Client struct {
	Config config.Config
	Runner execx.Runner
	Xtool  *xtool.Client
}

// NewWithRunner builds a device client with a caller-owned runner.
func NewWithRunner(cfg config.Config, runner execx.Runner) *Client {
	return &Client{Config: cfg, Runner: runner, Xtool: xtool.NewWithRunner(cfg, runner)}
}

// pymobile returns the private pymobiledevice3 binary.
func (c *Client) pymobile() (string, bool) {
	path := c.Config.PymobileBin()
	ok := config.IsExec(path) && config.IsExec(c.Config.PythonBin()) &&
		config.IsExec(c.Config.PymobilePython())
	return path, ok
}

func (c *Client) pymobileError() error {
	if !config.IsExec(c.Config.PythonBin()) || !config.IsExec(c.Config.PymobilePython()) {
		return fmt.Errorf("%w: private Python missing at %s; run idev setup --pymobile",
			ErrNoDeviceTool, c.Config.PythonBin())
	}
	return fmt.Errorf("%w: expected %s; run idev setup --pymobile", ErrNoDeviceTool, c.Config.PymobileBin())
}

// ConnectedDevices lists devices through xtool, libimobiledevice, or pymobiledevice3.
func (c *Client) ConnectedDevices() ([]xtool.Device, error) {
	failures := []string{}
	if c.Xtool.Available() {
		output, err := c.Xtool.Output([]string{"devices", "--no-wait"})
		if err == nil {
			return xtool.ParseDevices(output), nil
		}
		failures = append(failures, err.Error())
	}
	if devices, err := c.nativeDevices(); err == nil {
		return devices, nil
	} else if !errors.Is(err, ErrNoDeviceTool) {
		failures = append(failures, err.Error())
	}
	if devices, err := c.pymobileDevices(); err == nil {
		return devices, nil
	} else if !errors.Is(err, ErrNoDeviceTool) {
		failures = append(failures, err.Error())
	}
	if len(failures) > 0 {
		return nil, fmt.Errorf("device transport: %s", strings.Join(failures, "; "))
	}
	return nil, ErrNoDeviceTool
}

// List prints connected devices.
func (c *Client) List(_ io.Reader, stdout, _ io.Writer) error {
	devices, err := c.ConnectedDevices()
	if err != nil {
		return err
	}
	for _, device := range devices {
		if _, err := fmt.Fprintf(stdout, "%s [%s]: %s\n", device.Name, device.Connection, device.UDID); err != nil {
			return err
		}
	}
	return nil
}
