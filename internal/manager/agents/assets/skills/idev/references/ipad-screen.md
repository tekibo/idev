# iPad screen and control

`idev ipad-screen` mirrors and controls a USB-attached iPad. It does not build
apps. It uses Tailscale in userspace mode from `$IDEV_HOME`; no system daemon
and no `sudo`.

## Install

```bash
idev ipad-screen install
```

This writes:

- `$IDEV_HOME/bin/ipad-screen` — the command wrapper
- `$IDEV_HOME/config/ipad-screen/password` — mode 0600
- `$IDEV_HOME/state/ipad-screen/` — lifecycle state and logs
- `~/.local/share/applications/idev-ipad-screen.desktop`

There is no system unit. `idev ipad-screen start` launches the viewer as an
idev-managed background process.

## Start and stop

```bash
idev ipad-screen start --udid <udid>
idev ipad-screen start --udid <udid> --port 8080
idev ipad-screen status
idev ipad-screen stop
```

`start` checks Developer Mode, mounts the DDI through the rootless userspace
tunnel, binds the viewer to loopback, verifies the password, then publishes it
through `tailscale serve`. `status` prints the published HTTPS URL. `stop`
removes only its exact Serve mapping.

`run` is the foreground worker. `menu` is the desktop entry's interactive
prompt. Use the background process or manual start, not both.

## Prerequisites

1. Start userspace Tailscale from the private runtime:
   `idev tailscale start` (no system package, no `sudo`).
2. Sign in: `idev tailscale up`.
3. Grant Serve permission if needed: `idev tailscale set --operator=$USER`.
4. Connect the iPad by USB and enable Developer Mode and trust.
5. Restrict the published port in the tailnet ACL to the intended group.

Enabling userspace Tailscale, `tailscale up`, ACL changes, and the iPad trust
prompts are user actions. `idev doctor` warns when the userspace daemon socket
is missing. TUN-based `tunneld` and RSD paths are not part of the default; use
them only with an explicit privileged setup.

## Security

- The password file is private; never print its contents.
- The viewer binds loopback only; do not expose it on a LAN or public interface.
- The viewer is password-protected and Tailscale is the ingress boundary.
- If Serve is denied, stop and show the user the exact `idev tailscale set`
  command; do not change their Tailscale preferences.

## Files and validation

The config and state are under `$IDEV_HOME`; the password is mode 0600. The
install path and `status` are tested. A live display and Serve publication need
userspace Tailscale and a USB iPad. The viewer is CLI-only.
