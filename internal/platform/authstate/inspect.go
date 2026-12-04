package authstate

func Confirmed(manifest Manifest) bool {
	return manifest.Backup == ""
}

// CheckAccess fails closed when a recorded state tree or link is absent.
func CheckAccess(l Layout) error {
	manifest, err := LoadManifest(l.ManifestPath)
	if err != nil {
		return err
	}
	if err := checkManifest(l, manifest); err != nil {
		return err
	}
	return verifyLinks(l, manifest)
}

// CheckLayout fails closed when the state path or its link is absent.
func CheckLayout(l Layout) error {
	manifest, err := LoadManifest(l.ManifestPath)
	if err != nil {
		return err
	}
	if manifest.Xtool.SHA256 != "" {
		if err := l.RequireState(l.XtoolState); err != nil {
			return err
		}
	}
	if manifest.Pymobile.SHA256 != "" {
		if err := l.RequireState(l.PymobileState); err != nil {
			return err
		}
	}
	return verifyLinks(l, manifest)
}
