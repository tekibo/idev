package rust

import "errors"

// ErrPinMissing reports an incomplete toolchain pin.
var ErrPinMissing = errors.New("rust: the toolchain or rustup pin is missing from sources.lock")

// ErrArch reports an unsupported host architecture.
var ErrArch = errors.New("rust: unsupported architecture")

// ErrToolchain reports an incomplete private install.
var ErrToolchain = errors.New("rust: the private toolchain is incomplete")

// ErrTargets reports missing iOS standard libraries.
var ErrTargets = errors.New("rust: the iOS targets are not installed")

// ErrSDK reports a missing Darwin SDK.
var ErrSDK = errors.New("rust: the Darwin SDK is missing")
