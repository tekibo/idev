# Uninstall

`idev uninstall` removes the paths idev manages. Apple credentials, device
pairing records, and project files stay in place.

## Preview

```bash
idev uninstall --dry-run
idev uninstall --dry-run --json
idev uninstall --keep swift --keep xtool
```

The report lists every managed component, its exact paths, and the user state it
will not remove.

## Apply

```bash
idev uninstall
idev uninstall --keep pymobiledevice3
```

The CLI asks for the exact confirmation phrase `remove idev`. The latest report
is saved under `~/.local/state/idev`.

## Purge auth

Auth state is preserved by default. `--purge-auth` is the only path that
removes it, and it requires its own explicit confirmation phrase:

```bash
idev uninstall --dry-run --purge-auth          # list every auth path first
idev uninstall --purge-auth --confirm "remove idev and auth"
```

Without `--confirm`, the prompt asks for `remove idev and auth`. A bare
`remove idev` phrase is rejected in purge mode. `--purge-auth` removes:

- `$IDEV_HOME/state/xtool`, `$IDEV_HOME/state/pymobiledevice3`,
  `$IDEV_HOME/state/auth.json`, and the `auth-backup` tree
- the `~/.config/xtool` and `~/.pymobiledevice3` shims, plus
  `$IDEV_HOME/.local/share/pymobiledevice3`

A reinstall after a default uninstall does not require a new login; a reinstall
after `--purge-auth` does.

## Keepable tools

| ID | Tool |
|---|---|
| `swift` | Swift toolchain and SourceKit-LSP |
| `xtool` | xtool signer |
| `python` | Portable Python runtime |
| `pymobiledevice3` | pymobiledevice3 and its private venv |
| `cocoapods` | Portable Ruby and CocoaPods gem tree |
| `rust` | Private rustup, cargo, rustc and the iOS targets |
| `rcodesign` | rcodesign |
| `ipsw` | ipsw |

Keeping xtool keeps Swift; keeping pymobiledevice3 keeps its private Python.
A partial uninstall leaves the kept tools in place; idev will no longer update
them.

## Removed

- `$IDEV_HOME/apple-tools`, `react-native`, `xcode-arm` (the generic Xcode
  arm and its SDK view), `xcode-tools`
- imported `Xcode.xip` files in `$IDEV_HOME/xcode` unless `--keep xcode`
- `$IDEV_HOME/flutter`, `kmp`, `dotnet`, `rust`, `shells`
- the private runtime: Python, Node, Ruby, git, OpenSSL, libimobiledevice,
  usbmuxd and the prebuilt helpers
- `$IDEV_HOME/skills/idev` and the links in `~/.claude/skills` and `~/.agents/skills`
- `$IDEV_HOME/bin/ipad-screen`, its desktop entry, and its user unit
- the private Darwin SDK
- Swift Build and the React Native engine
- `$IDEV_HOME/config` and `$IDEV_HOME/cache`, plus non-auth state files
- `~/.local/bin/idev` when it is the installed binary

## Kept

- auth state: `$IDEV_HOME/state/xtool`, `$IDEV_HOME/state/pymobiledevice3`,
  `$IDEV_HOME/state/auth.json`, the `$IDEV_HOME/state/auth-backup` backup, and
  the `~/.config/xtool` and `~/.pymobiledevice3` shims, unless `--purge-auth`
  is used
- `$IDEV_HOME/xcode/*.xip` with `--keep xcode`
- an existing `$HOME/pymobile3-venv` compatibility symlink; idev never creates
  or removes it
- `~/.local/share/xtool` (an older xtool sign-in; not read by current xtool)
- `~/.appstoreconnect`
- the `<!-- idev:begin -->` section in agent instructions; run
  `idev agents uninstall` first to remove it
- project files, `node_modules`, `ios/Pods`, and build output

The auth state survives uninstall so a reinstall does not require a new login.
`--purge-auth` removes it explicitly.
