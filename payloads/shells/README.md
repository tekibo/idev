# JavaScript shell arm

Capacitor, Ionic and Cordova apps. The shell's own CLI writes the iOS Xcode
project, then the xcode arm builds it. The arm adds nothing to the app except
the private npm prefix below.

- `package.json`, `package-lock.json`: the pinned CLI set. `idev setup --flow
  shells` installs the payload at `$IDEV_HOME/shells` and runs `npm ci` with the
  private Node and npm. The lock pins every package version, registry URL and
  integrity hash.
- Capacitor CLI `8.6.3` and Cordova CLI `13.0.0` are the pins in
  `sources.lock`. A project-local CLI under `node_modules` wins so the app
  keeps its own version.
- Ionic is a Capacitor app. `idev ionic` requires the Ionic markers and then
  drives the same Capacitor CLI; there is no second Ionic engine.
- The shell CLI runs as `$IDEV_HOME/node/bin/node <cli>`, with the private npm
  prefix first on `PATH` and `npm_config_prefix`/`npm_config_cache` under
  `$IDEV_HOME`. No system Node, npm or npx is used.
- The generated `.xcodeproj`/`.xcworkspace` builds with
  `$IDEV_HOME/xcode/bin/build-project` (sweetpad and the arm SDK view), not the
  RN arm.
- A Capacitor app on CocoaPods needs the shared CocoaPods layer
  (`idev setup --cocoapods`); the arm fails with that hint instead of falling
  back to a system `pod`.
