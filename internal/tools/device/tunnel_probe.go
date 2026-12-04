package device

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func (c *Client) supportsUserspace() bool {
	output, err := c.Runner.Output(execx.Command{
		Name: c.Config.PymobileBin(),
		Args: []string{"apps", "install", "--help"},
	})
	if err != nil {
		return false
	}
	text := string(output)
	return strings.Contains(text, "--remotepairing") && strings.Contains(text, "--tunnel")
}

func (c *Client) browseRemotePairing() ([]string, error) {
	command := execx.Command{
		Name: c.Config.PymobileBin(),
		Args: []string{"remote", "browse", "--timeout", "1"},
	}
	output, err := outputWithTimeout(c.Runner, 3*time.Second, command)
	if err != nil {
		return nil, err
	}
	var listing struct {
		Wifi []struct {
			Identifier string `json:"identifier"`
		} `json:"wifi"`
	}
	if err := json.Unmarshal(output, &listing); err != nil {
		return nil, err
	}
	devices := make([]string, 0, len(listing.Wifi))
	for _, device := range listing.Wifi {
		if device.Identifier != "" {
			devices = append(devices, device.Identifier)
		}
	}
	return devices, nil
}

func pairingRecords(cfg config.Config) []string {
	directories := []string{cfg.PymobileRecords()}
	if home := config.UserHome(); home != "" {
		directories = append(directories, filepath.Join(home, ".pymobiledevice3"))
	}
	seen := map[string]bool{}
	records := []string{}
	for _, directory := range directories {
		paths, err := filepath.Glob(filepath.Join(directory, "remote_*.plist"))
		if err != nil {
			continue
		}
		for _, path := range paths {
			name := strings.TrimSuffix(filepath.Base(path), ".plist")
			id := strings.TrimPrefix(name, "remote_")
			if !seen[id] {
				seen[id] = true
				records = append(records, id)
			}
		}
	}
	sort.Strings(records)
	return records
}

func tunneldReachable(address string) bool {
	client := http.Client{Timeout: 500 * time.Millisecond}
	response, err := client.Get("http://" + strings.TrimPrefix(address, "http://"))
	if err != nil {
		return false
	}
	defer response.Body.Close()
	return response.StatusCode == http.StatusOK
}

func outputWithTimeout(runner execx.Runner, timeout time.Duration, command execx.Command) ([]byte, error) {
	if contextual, ok := runner.(execx.ContextRunner); ok {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		return contextual.OutputContext(ctx, command)
	}
	return runner.Output(command)
}
