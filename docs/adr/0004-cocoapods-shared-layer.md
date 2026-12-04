# One shared CocoaPods layer on portable Ruby

The system Ruby was a workaround for upstream not shipping a portable interpreter. Upstream now pins Homebrew's portable Ruby 3.4.6, CocoaPods 1.16.2 and a complete `gems.lock`. idev adopts that set, removes `system.ruby` and `system.ruby_bundler`, and keeps one CocoaPods layer for the RN and xcode arms. The layer carries upstream's `linux.rb`, `node-linux.js` and shims, plus idev's wrapper, Expo patch and `PATH` hooks. Native gems build with the bundled clang and make. CocoaPods 1.17.0 is a later, separately tested bump.

## Consequences

- The host no longer supplies Ruby or Bundler.
- The layer is about 70 MB and needs `cc` and `make`, which are bundled.
- Two Node preloads are not allowed; idev's platform gate and upstream's scanner fix merge into one.
- RN and generic Xcode both exercise the layer in the verification matrix.
