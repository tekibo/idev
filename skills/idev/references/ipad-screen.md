# iPad screen and control

`idev ipad-screen` mirrors and controls a USB-attached iPad. It does not build
apps. It starts a password-protected HTTPS viewer on loopback and publishes it
through Tailscale Serve, in userspace from `$IDEV_HOME`; no system daemon and no
`sudo`.

## Install

```bash
idev ipad-screen install
```

This writes the command link, a desktop menu entry, and a disabled user unit.
Config and state stay under `$IDEV_HOME`; the viewer password is a `0600` file.

## Start and stop

```bash
idev ipad-screen start --udid <udid>
idev ipad-screen start --udid <udid> --port 8080
idev ipad-screen start --udid <udid> --upgrade   # upgrade an old pymobiledevice3 venv
idev ipad-screen status
idev ipad-screen stop
idev ipad-screen run --udid <udid>               # foreground worker
idev ipad-screen menu                           # interactive prompt
```

`start` checks Developer Mode, mounts the DDI through the rootless userspace
tunnel, binds the viewer to loopback, verifies the password, then publishes it
through `tailscale serve`. `status` prints the published HTTPS URL. `stop`
removes only its exact Serve mapping. Use the background process or manual
start, not both.

## Prerequisites

1. `tailscale` is available on `PATH` and its daemon socket exists (userspace
   Tailscale under `$IDEV_HOME` is the supported setup).
2. The user is signed in to the tailnet.
3. Serve is permitted for the user (operator or ACL).
4. The iPad is connected by USB with Developer Mode and trust enabled.
5. The tailnet ACL restricts the published port to the intended group.

Starting Tailscale, signing in, ACL changes, and the iPad trust prompts are
user actions; idev has no command that performs them. `idev doctor` warns when
the userspace daemon socket is missing.

## Security

- The password file is private; never print its contents.
- The viewer binds loopback only; do not expose it on a LAN or public interface.
- The viewer is password-protected and Tailscale is the ingress boundary.
- If Serve is denied, stop and show the user the exact Tailscale command or
  setting; do not change their Tailscale preferences.

## Validation

The install path and `status` are tested. A live display and Serve publication
need userspace Tailscale and a USB iPad. The viewer is CLI-only.
