package authstate

import (
	"fmt"
	"os"
	"path/filepath"
)

func swapItems(l Layout, items []*item) error {
	for _, entry := range items {
		for _, real := range entry.reals {
			if err := removeAll(real); err != nil {
				return err
			}
		}
		for _, link := range entry.links {
			if err := createLink(link, entry.state); err != nil {
				return err
			}
		}
	}
	return nil
}

func createLink(link, state string) error {
	ok, err := linked(link, state)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	if exists(link) {
		info, err := os.Lstat(link)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("%w: %s is not idev auth state", ErrConflict, link)
		}
		if err := os.Remove(link); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		return err
	}
	if err := os.Symlink(state, link); err != nil {
		return fmt.Errorf("%w: cannot link %s to %s (%v); use idev auth migrate --bind", ErrLinkMissing, link, state, err)
	}
	return nil
}

func verifyItems(l Layout, items []*item) error {
	for _, entry := range items {
		if err := VerifyTree(entry.state, entry.tree); err != nil {
			return err
		}
		for _, link := range entry.links {
			if err := l.RequireLink(link, entry.state); err != nil {
				return err
			}
		}
		if entry.name == "xtool" && entry.token.SHA256 != "" {
			token, err := HashFile(l.XtoolToken)
			if err != nil {
				return err
			}
			if !SameTree(entry.token, token) {
				return fmt.Errorf("%w: token changed at %s", ErrConflict, l.XtoolToken)
			}
		}
	}
	return nil
}

func rollback(l Layout, items []*item, backup string) {
	root := ""
	if backup != "" {
		root = filepath.Join(l.StateRoot, backup)
	}
	for _, entry := range items {
		for _, link := range entry.links {
			if ok, _ := linked(link, entry.state); ok {
				info, err := os.Lstat(link)
				if err == nil && info.Mode()&os.ModeSymlink != 0 {
					_ = os.Remove(link)
				}
			}
		}
		if entry.backup != "" {
			for _, real := range entry.reals {
				_ = removeAll(real)
				if err := CopyTree(entry.backup, real); err != nil {
					continue
				}
				_ = VerifyTree(real, entry.tree)
			}
		}
		if entry.created {
			_ = removeAll(entry.state)
		}
	}
	if root != "" {
		_ = removeAll(root)
	}
}
