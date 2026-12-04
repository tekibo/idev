package xcodetools

import "errors"

var (
	// ErrSwiftMissing reports the private Swift toolchain is absent.
	ErrSwiftMissing = errors.New("private Swift toolchain not installed; run idev setup --swift")
	// ErrPythonMissing reports the private interpreter is absent.
	ErrPythonMissing = errors.New("private Python not installed; run idev setup --python")
	// ErrGitMissing reports the private git is absent.
	ErrGitMissing = errors.New("private git not installed; run idev setup --runtime")
	// ErrPayloadMissing reports an archive without the install scripts.
	ErrPayloadMissing = errors.New("xcode-tools payload is missing the install scripts")
	// ErrToolInstall reports a tool that did not build or run.
	ErrToolInstall = errors.New("xcode-tools: a tool is not usable")
)
