// One arm host adapter, loaded with Bun's --preload through BUN_OPTIONS (one/env.sh).
//
// Two things One's Apple build takes from the host are answered on Linux here:
//
//  - process.platform / process.arch: One refuses Apple targets unless the host
//    is an Apple Silicon Mac (core-abi/apple/cli.ts, one-native-engine/webCli.ts).
//    Bun defines both as writable properties, so the checks see darwin/arm64.
//    Everything Darwin it then runs is answered by the shims in one/bin.
//  - the runtime's image tool: a macOS arm64 executable (2-prepare-image).
//    execFileSync is redirected to the Linux replacement, one/tools/prepare-image.py.
//    The hook is on the module object, which ESM named imports read at call time.
const childProcess = require('node:child_process')
const imageTool = process.env.ONE_IMAGE_TOOL
if (imageTool) {
  const realExecFileSync = childProcess.execFileSync
  const isImageTool = (command) => /(^|\/)2-prepare-image$/.test(String(command))
  childProcess.execFileSync = function (command, args, options) {
    if (isImageTool(command)) command = imageTool
    return realExecFileSync.call(this, command, args, options)
  }
}
Object.defineProperty(process, 'platform', { value: 'darwin', configurable: true })
Object.defineProperty(process, 'arch', { value: 'arm64', configurable: true })
