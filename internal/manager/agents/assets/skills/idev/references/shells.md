# JavaScript shells (Capacitor, Ionic, Cordova)

```bash
idev setup --flow shells   # payload and pinned CLIs in the private npm prefix
idev capacitor add         # write ios/App only
idev capacitor sync        # copy web assets and plugins only
idev capacitor build       # sync and build with the xcode arm
idev ionic build           # same engine; requires the Ionic markers
idev cordova add
idev cordova prepare       # prepare platforms/ios only
idev cordova build         # prepare and build
idev build                 # detects Capacitor/Cordova and routes here
```

Every subcommand accepts `--dry-run` (print the CLI and private prefix),
`--json` (emit the plan), `--release`, and `--device` (`build` also takes them).
The default build is the simulator layout.

The Capacitor and Cordova CLIs run as `$IDEV_HOME/node/bin/node <cli>`. A
project-local CLI under `node_modules` wins; otherwise the pinned private
prefix at `$IDEV_HOME/shells` is installed on demand with the private npm.
System Node, npm and npx are never used.

The shell CLI writes `ios/App` (Capacitor; `capacitor.config.json` may move it)
or `platforms/ios` (Cordova). The xcode arm then builds that project. A
Capacitor app on CocoaPods needs `idev setup --cocoapods`; the arm fails with
that hint instead of using a system `pod`.
