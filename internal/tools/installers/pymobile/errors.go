package pymobile

import "errors"

var (
	// ErrPythonMissing reports that the private Python is absent.
	ErrPythonMissing = errors.New("private Python runtime not installed; run idev setup --python")
	// ErrVenvMissing reports that the venv interpreter is absent.
	ErrVenvMissing = errors.New("venv Python not found")
	// ErrVersionMismatch reports a pymobiledevice3 version outside the pin.
	ErrVersionMismatch = errors.New("pymobiledevice3 version mismatch")
)
