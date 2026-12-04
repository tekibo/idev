package authstate

import "fmt"

// SameTree compares two trees by digest.
func SameTree(left, right Tree) bool {
	return left.SHA256 != "" && left.SHA256 == right.SHA256 && left.Files == right.Files
}

// VerifyTree compares a live tree with a recorded digest.
func VerifyTree(root string, want Tree) error {
	got, err := HashTree(root)
	if err != nil {
		return err
	}
	if !SameTree(got, want) {
		return fmt.Errorf("%w: %s changed", ErrConflict, root)
	}
	return nil
}
