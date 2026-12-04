package device

import (
	"fmt"
	"os"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// TunnelMode selects the network transport for an Apple TV install.
type TunnelMode string

// Tunnel transports. Userspace opens no TUN device and needs no root.
const (
	TunnelUserspace TunnelMode = "userspace"
	TunnelTunneld   TunnelMode = "tunneld"
)

// TunnelOptions describes one network device command.
type TunnelOptions struct {
	Mode    TunnelMode
	UDID    string
	Tunneld string
	DevURL  string
}

// TunnelInstallCommand builds the pymobiledevice3 install command.
func (c *Client) TunnelInstallCommand(bundle string, opts TunnelOptions) (execx.Command, error) {
	if _, err := os.Stat(bundle); err != nil {
		return execx.Command{}, fmt.Errorf("%s: no such file", bundle)
	}
	return c.tunnelCommand([]string{"apps", "install", bundle}, opts)
}

// TunnelLaunchCommand builds the pymobiledevice3 launch command.
func (c *Client) TunnelLaunchCommand(bundleID string, opts TunnelOptions) (execx.Command, error) {
	if bundleID == "" {
		return execx.Command{}, fmt.Errorf("--bundle-id is required")
	}
	target := bundleID
	if opts.DevURL != "" {
		target += " --initialUrl " + opts.DevURL
	}
	args := []string{"developer", "dvt", "launch", target, "--kill-existing"}
	return c.tunnelCommand(args, opts)
}

// TunnelPairCommand builds the network RemotePairing command.
func (c *Client) TunnelPairCommand(args []string) (execx.Command, error) {
	pmd, ok := c.pymobile()
	if !ok {
		return execx.Command{}, c.tunnelError()
	}
	return execx.Command{
		Name: pmd,
		Args: append([]string{"remote", "pair"}, args...),
		Env:  os.Environ(),
	}, nil
}

func (c *Client) tunnelCommand(args []string, opts TunnelOptions) (execx.Command, error) {
	pmd, ok := c.pymobile()
	if !ok {
		return execx.Command{}, c.tunnelError()
	}
	transport, err := tunnelTransport(opts)
	if err != nil {
		return execx.Command{}, err
	}
	return execx.Command{
		Name: pmd,
		Args: append(args, transport...),
		Env:  os.Environ(),
	}, nil
}

func (c *Client) tunnelError() error {
	if !config.IsExec(c.Config.PythonBin()) || !config.IsExec(c.Config.PymobilePython()) {
		return fmt.Errorf("%w: private Python missing at %s; expected venv at %s; run idev setup --pymobile",
			ErrNoTunnelTool, c.Config.PythonBin(), c.Config.PymobileRoot())
	}
	return fmt.Errorf("%w: expected %s; run idev setup --pymobile",
		ErrNoTunnelTool, c.Config.PymobileBin())
}

func tunnelTransport(opts TunnelOptions) ([]string, error) {
	mode := opts.Mode
	if mode == "" {
		mode = TunnelUserspace
	}
	if opts.UDID != "" && opts.Tunneld != "" {
		return nil, fmt.Errorf("--udid and --tunnel are mutually exclusive")
	}
	switch mode {
	case TunnelUserspace:
		if opts.Tunneld != "" {
			return nil, fmt.Errorf("the userspace transport takes --udid, not --tunnel")
		}
		args := []string{"--remotepairing"}
		if opts.UDID != "" {
			args = append(args, "--udid", opts.UDID)
		}
		return args, nil
	case TunnelTunneld:
		spec := strings.TrimSpace(opts.Tunneld)
		if spec == "" {
			return nil, fmt.Errorf("--tunnel needs a UDID or UDID@HOST:PORT")
		}
		return []string{"--tunnel", spec}, nil
	default:
		return nil, fmt.Errorf("unknown tunnel transport %q", mode)
	}
}
