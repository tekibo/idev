package authstate

import (
	"fmt"
	"os"
)

type item struct {
	name    string
	state   string
	links   []string
	source  string
	reals   []string
	adopted bool
	created bool
	tree    Tree
	token   Tree
	backup  string
}

func discover(l Layout) ([]*item, error) {
	xtool, err := xtoolItem(l)
	if err != nil {
		return nil, err
	}
	pymobile, err := pymobileItem(l)
	if err != nil {
		return nil, err
	}
	items := []*item{}
	for _, candidate := range []*item{xtool, pymobile} {
		if candidate != nil {
			items = append(items, candidate)
		}
	}
	return items, nil
}

func xtoolItem(l Layout) (*item, error) {
	entry := &item{name: "xtool", state: l.XtoolState, links: []string{l.XtoolLink}}
	if linkIsForeign(l.XtoolLink, l.XtoolState) {
		return nil, fmt.Errorf("%w: %s is not idev auth state", ErrConflict, l.XtoolLink)
	}
	addSource(entry, l.XtoolLink)
	if len(entry.reals) > 0 {
		entry.source = entry.reals[0]
	}
	if !exists(l.XtoolState) && entry.source == "" {
		return nil, nil
	}
	entry.adopted = entry.source == "" && exists(l.XtoolState)
	return entry, nil
}

func pymobileItem(l Layout) (*item, error) {
	entry := &item{name: "pymobiledevice3", state: l.PymobileState, links: []string{l.PymobileLink, l.PymobileXDG}}
	for _, path := range entry.links {
		if linkIsForeign(path, l.PymobileState) {
			return nil, fmt.Errorf("%w: %s is not idev auth state", ErrConflict, path)
		}
		addSource(entry, path)
	}
	if len(entry.reals) > 1 {
		first, err := HashTree(entry.reals[0])
		if err != nil {
			return nil, err
		}
		for _, other := range entry.reals[1:] {
			tree, err := HashTree(other)
			if err != nil {
				return nil, err
			}
			if !SameTree(first, tree) {
				return nil, fmt.Errorf("%w: %s and %s differ", ErrConflict, entry.reals[0], other)
			}
		}
	}
	if len(entry.reals) > 0 {
		entry.source = entry.reals[0]
	}
	if !exists(l.PymobileState) && entry.source == "" {
		return nil, nil
	}
	entry.adopted = entry.source == "" && exists(l.PymobileState)
	return entry, nil
}

func addSource(entry *item, path string) {
	info, err := os.Lstat(path)
	if err != nil {
		return
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return
	}
	entry.reals = append(entry.reals, path)
}
