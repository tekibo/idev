package xtool

import "errors"

// ErrMissing reports that xtool was not found.
var ErrMissing = errors.New("xtool not found")

// ErrSecretArg reports a secret value passed in argv.
var ErrSecretArg = errors.New("secret values must be entered at the prompt; do not pass them in argv")

// ErrReadOnly reports an auth subcommand that would change the token.
var ErrReadOnly = errors.New("idev auth is read-only; run xtool auth directly, then idev auth status")
