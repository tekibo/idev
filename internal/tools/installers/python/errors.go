package python

import "errors"

var (
	// ErrPinMissing reports an empty portable Python pin.
	ErrPinMissing = errors.New("private Python pin is missing")
	// ErrArch reports an unsupported host architecture.
	ErrArch = errors.New("unsupported private Python architecture")
	// ErrInterpreterMissing reports an archive without bin/python3.
	ErrInterpreterMissing = errors.New("private Python interpreter missing after install")
	// ErrVersionMismatch reports a Python version outside the pin.
	ErrVersionMismatch = errors.New("private Python version mismatch")
)
