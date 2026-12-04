package authstate

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func prepareItems(l Layout, items []*item) error {
	for _, entry := range items {
		if exists(entry.state) {
			tree, err := HashTree(entry.state)
			if err != nil {
				return err
			}
			entry.tree = tree
			if entry.source != "" {
				source, err := HashTree(entry.source)
				if err != nil {
					return err
				}
				if !SameTree(tree, source) {
					return fmt.Errorf("%w: %s and %s differ", ErrConflict, entry.source, entry.state)
				}
			}
		} else {
			if entry.source == "" {
				continue
			}
			source, err := HashTree(entry.source)
			if err != nil {
				return err
			}
			temporary := entry.state + ".tmp"
			_ = removeAll(temporary)
			if err := CopyTree(entry.source, temporary); err != nil {
				return err
			}
			if err := VerifyTree(temporary, source); err != nil {
				_ = removeAll(temporary)
				return err
			}
			if err := os.MkdirAll(filepath.Dir(entry.state), 0700); err != nil {
				return err
			}
			if err := os.Rename(temporary, entry.state); err != nil {
				return err
			}
			entry.tree = source
			entry.created = true
		}
		if entry.name == "xtool" {
			token := filepath.Join(entry.state, "data", "XTLAuthToken")
			if isRealFile(token) {
				hash, err := HashFile(token)
				if err != nil {
					return err
				}
				entry.token = hash
			}
		}
	}
	return nil
}

func refreshItems(items []*item) error {
	for _, entry := range items {
		tree, err := HashTree(entry.state)
		if err != nil {
			return err
		}
		entry.tree = tree
		if entry.name == "xtool" {
			token := filepath.Join(entry.state, "data", "XTLAuthToken")
			if isRealFile(token) {
				hash, err := HashFile(token)
				if err != nil {
					return err
				}
				entry.token = hash
			}
		}
	}
	return nil
}

func backupItems(l Layout, items []*item) (string, error) {
	needed := false
	for _, entry := range items {
		if len(entry.reals) > 0 {
			needed = true
		}
	}
	if !needed {
		return "", nil
	}
	relative := filepath.Join("auth-backup", time.Now().UTC().Format("20060102T150405Z"))
	root := filepath.Join(l.StateRoot, relative)
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	for _, entry := range items {
		if len(entry.reals) == 0 {
			continue
		}
		entry.backup = filepath.Join(root, entry.name)
		if err := CopyTree(entry.reals[0], entry.backup); err != nil {
			_ = removeAll(root)
			return "", err
		}
		if err := VerifyTree(entry.backup, entry.tree); err != nil {
			_ = removeAll(root)
			return "", err
		}
	}
	return relative, nil
}
