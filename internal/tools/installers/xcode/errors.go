package xcode

import "errors"

var (
	// ErrPythonMissing reports the private interpreter is absent.
	ErrPythonMissing = errors.New("private Python not installed; run idev setup --python")
	// ErrSwiftMissing reports the private Swift toolchain is absent.
	ErrSwiftMissing = errors.New("private Swift toolchain not installed; run idev setup --swift")
	// ErrPayloadMissing reports an archive without the arm commands.
	ErrPayloadMissing = errors.New("xcode payload is missing linux-bin/xcodebuild")
	// ErrSweetpadVersion reports an archive outside the pin.
	ErrSweetpadVersion = errors.New("sweetpad version does not match the pin")
	// ErrSDKView reports an unusable SDK view.
	ErrSDKView = errors.New("the xcode arm SDK view is not usable")
)
