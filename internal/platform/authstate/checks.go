package authstate

import (
	"fmt"
	"os"
	"path/filepath"
)

func checkManifest(l Layout, manifest Manifest) error {
	if manifest.Xtool.SHA256 != "" {
		if err := l.RequireState(l.XtoolState); err != nil {
			return err
		}
		if err := VerifyTree(l.XtoolState, manifest.Xtool); err != nil {
			return err
		}
	}
	if manifest.Pymobile.SHA256 != "" {
		if err := l.RequireState(l.PymobileState); err != nil {
			return err
		}
		if err := VerifyTree(l.PymobileState, manifest.Pymobile); err != nil {
			return err
		}
	}
	if manifest.Token.SHA256 != "" {
		token, err := HashFile(filepath.Join(l.XtoolState, "data", "XTLAuthToken"))
		if err != nil {
			return err
		}
		if !SameTree(manifest.Token, token) {
			return fmt.Errorf("%w: token hash changed; run idev auth migrate --adopt", ErrConflict)
		}
	}
	return nil
}

func ensureLinks(l Layout, manifest Manifest) error {
	for _, link := range expectedLinks(l, manifest) {
		state := linkState(l, link)
		if !exists(link) {
			if manifest.Mode == ModeBind {
				return fmt.Errorf("%w: mount %s at %s", ErrLinkMissing, state, link)
			}
			if err := createLink(link, state); err != nil {
				return err
			}
			continue
		}
		if manifest.Mode == ModeBind {
			if !samePath(link, state) {
				return fmt.Errorf("%w: mount %s at %s", ErrLinkMissing, state, link)
			}
			continue
		}
		if ok, _ := linked(link, state); !ok {
			info, err := os.Lstat(link)
			if err != nil {
				return err
			}
			if info.Mode()&os.ModeSymlink == 0 {
				return fmt.Errorf("%w: %s -> %s", ErrLinkMissing, link, state)
			}
			if err := os.Remove(link); err != nil {
				return err
			}
			if err := createLink(link, state); err != nil {
				return err
			}
		}
	}
	return nil
}

func verifyLinks(l Layout, manifest Manifest) error {
	for _, link := range expectedLinks(l, manifest) {
		state := linkState(l, link)
		if manifest.Mode == ModeBind {
			if !samePath(link, state) {
				return fmt.Errorf("%w: mount %s at %s", ErrLinkMissing, state, link)
			}
			continue
		}
		if err := l.RequireLink(link, state); err != nil {
			return err
		}
	}
	return nil
}

func expectedLinks(l Layout, manifest Manifest) []string {
	links := []string{}
	if manifest.Xtool.SHA256 != "" {
		links = append(links, l.XtoolLink)
	}
	if manifest.Pymobile.SHA256 != "" {
		links = append(links, l.PymobileLink, l.PymobileXDG)
	}
	return links
}

func linkState(l Layout, link string) string {
	if link == l.XtoolLink {
		return l.XtoolState
	}
	return l.PymobileState
}
