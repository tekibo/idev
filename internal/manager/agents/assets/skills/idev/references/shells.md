# JavaScript shells (Capacitor, Ionic, Cordova)

```bash
idev setup --flow shells   # payload and pinned CLIs in the private npm prefix
idev capacitor build       # add/sync ios and build with the xcode arm
idev capacitor sync        # copy web assets and plugins only
idev capacitor add         # write ios/App only
idev ionic build           # same engine; requires the Ionic markers
idev cordova build         # prepare platforms/ios and build
idev cordova prepare       # prepare only
idev build                 # detects capacitor/cordova and routes here
```

The Capacitor and Cordova CLIs run as `$IDEV_HOME/node/bin/node <cli>`. A
project-local CLI under `node_modules` wins; otherwise the pinned private
prefix at `$IDEV_HOME/shells` is installed on demand with the private npm.
System Node, npm and npx are never used.

The shell CLI writes `ios/App` (Capacitor; `capacitor.config.json` may move it)
or `platforms/ios` (Cordova). The xcode arm then builds that project. A
Capacitor app on CocoaPods needs `idev setup --cocoapods`; the arm fails with
that hint instead of using a system `pod`.
