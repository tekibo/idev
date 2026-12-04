package authstate

// StatusFunc reads the account state before and after a swap.
type StatusFunc func() (Status, error)

// Options control one migration.
type Options struct {
	Mode   string
	Adopt  bool
	Status StatusFunc
}

// Result reports one migration or ensure run.
type Result struct {
	Migrated   bool     `json:"migrated"`
	Already    bool     `json:"already"`
	Adopted    bool     `json:"adopted,omitempty"`
	Mode       string   `json:"mode,omitempty"`
	Backup     string   `json:"backup,omitempty"`
	NeedsMount bool     `json:"needs_mount,omitempty"`
	Commands   []string `json:"commands,omitempty"`
	Status     Status   `json:"status,omitempty"`
}

// StatusEqual compares the fields that must survive a migration.
func StatusEqual(left, right Status) bool {
	return left.Available == right.Available &&
		left.SignedIn == right.SignedIn &&
		left.Account == right.Account &&
		left.Team == right.Team &&
		left.Expiry == right.Expiry
}
