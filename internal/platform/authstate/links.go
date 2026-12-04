package authstate

import (
	"fmt"
	"os"
	"path/filepath"
)

// RequireLinkedState fails closed when a shim points at a missing volume.
func (l Layout) RequireLinkedState() error {
	for _, pair := range [][2]string{
		{l.XtoolLink, l.XtoolState},
		{l.PymobileLink, l.PymobileState},
		{l.PymobileXDG, l.PymobileState},
	} {
		info, err := os.Lstat(pair[0])
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if _, err := os.Stat(pair[1]); err != nil {
			return fmt.Errorf("%w: %s; mount the idev volume at %s", ErrStateMissing, pair[1], l.Home)
		}
	}
	return nil
}

// LinkOK reports whether a hardcoded path resolves to the private state.
func LinkOK(link, state string) (bool, error) {
	return linked(link, state)
}

// linked reports whether link resolves to state, including a bind mount.
func linked(link, state string) (bool, error) {
	info, err := os.Lstat(link)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(link)
		if err != nil {
			return false, nil
		}
		want, err := filepath.EvalSymlinks(state)
		if err != nil {
			return false, err
		}
		return target == want, nil
	}
	if !info.IsDir() {
		return false, nil
	}
	stateInfo, err := os.Stat(state)
	if err != nil {
		return false, err
	}
	return os.SameFile(info, stateInfo), nil
}

// samePath reports whether two entries name the same inode.
func samePath(a, b string) bool {
	left, err := os.Stat(a)
	if err != nil {
		return false
	}
	right, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(left, right)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func isRealDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func isRealFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func linkIsForeign(path, state string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if info.Mode()&os.ModeSymlink != 0 {
		ok, err := linked(path, state)
		if err != nil {
			return false
		}
		if ok {
			return false
		}
		_, targetErr := filepath.EvalSymlinks(path)
		return targetErr == nil
	}
	if info.IsDir() {
		if !exists(state) {
			return false
		}
		return !samePath(path, state)
	}
	return true
}
