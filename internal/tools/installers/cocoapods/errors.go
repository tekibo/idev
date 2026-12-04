package cocoapods

import "errors"

var (
	// ErrGemMissing reports that the private Ruby and gem command are absent.
	ErrGemMissing = errors.New("gem not found on PATH; the private Ruby runtime is not installed")
	// ErrVersionMismatch reports a CocoaPods version outside the pin.
	ErrVersionMismatch = errors.New("CocoaPods version mismatch")
)
