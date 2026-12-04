// Package system reports the host floor required by idev.
package system

// Check is one host-floor item.
type Check struct {
	ID        string `json:"id"`
	Class     string `json:"class"`
	Status    string `json:"status"`
	FixableBy string `json:"fixable_by"`
	Detail    string `json:"detail"`
	Hint      string `json:"hint"`
	Version   string `json:"version,omitempty"`
	Critical  bool   `json:"critical"`
}

// Status values.
const (
	StatusOK      = "ok"
	StatusMissing = "missing"
	StatusWarn    = "warn"
)

// Class values.
const ClassHost = "host"

// Fix owners.
const (
	FixUser = "user"
	FixIdev = "idev"
	FixHost = "host"
)

// OK reports a passing check.
func (c Check) OK() bool {
	return c.Status == StatusOK
}
