package cocoapods

import "errors"

var (
	// ErrRubyPinMissing reports an unsupported host architecture without a Ruby pin.
	ErrRubyPinMissing = errors.New("no portable Ruby pin for this architecture")
	// ErrRubyLayout reports a portable Ruby archive without the expected layout.
	ErrRubyLayout = errors.New("portable Ruby archive has no version directory")
	// ErrRubyMissing reports that the private Ruby executable is absent.
	ErrRubyMissing = errors.New("private Ruby is not installed")
	// ErrRubyVersion reports a private Ruby version outside the pin.
	ErrRubyVersion = errors.New("portable Ruby version mismatch")
	// ErrVersionMismatch reports a CocoaPods version outside the pin.
	ErrVersionMismatch = errors.New("CocoaPods version mismatch")
)
