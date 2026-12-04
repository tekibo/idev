package config

import "errors"

func validateLock(lock Lock) error {
	if lock.AppleDev.Commit == "" || lock.AppleDev.XtoolSHA == "" {
		return errors.New("lock: apple-dev commit or xtool SHA is empty")
	}
	if lock.Idev.Pymobiledevice3 == "" || lock.Idev.Cocoapods == "" {
		return errors.New("lock: idev component pin is empty")
	}
	if lock.Idev.Python.Version == "" || lock.Idev.Python.AMD64.URL == "" ||
		lock.Idev.Python.AMD64.SHA256 == "" || lock.Idev.Python.ARM64.URL == "" ||
		lock.Idev.Python.ARM64.SHA256 == "" {
		return errors.New("lock: private Python pin is empty")
	}
	if lock.Idev.Ruby.Version == "" || lock.Idev.Ruby.AMD64.URL == "" ||
		lock.Idev.Ruby.ARM64.URL == "" || lock.Idev.Ruby.AMD64.SHA256 == "" ||
		lock.Idev.Ruby.ARM64.SHA256 == "" {
		return errors.New("lock: portable Ruby pin is empty")
	}
	if lock.AppleDev.SDKStamp == "" || lock.AppleDev.Rcodesign.Version == "" || lock.AppleDev.Ipsw.Version == "" {
		return errors.New("lock: apple-dev binary pin is empty")
	}
	if lock.Idev.SwiftBuild.SHA == "" {
		return errors.New("lock: Swift Build pin is empty")
	}
	if err := validateMultiPlatform(lock.AppleDev.MultiPlatform); err != nil {
		return err
	}
	if err := validateIdevPins(lock.Idev); err != nil {
		return err
	}
	sweetpad := lock.Idev.Sweetpad
	if sweetpad.Version == "" || sweetpad.AMD64.URL == "" || sweetpad.AMD64.SHA256 == "" ||
		sweetpad.ARM64.URL == "" || sweetpad.ARM64.SHA256 == "" {
		return errors.New("lock: sweetpad pin is empty")
	}
	if err := validateRust(lock.Idev.Rust); err != nil {
		return err
	}
	if err := validateGames(lock.Idev.Games); err != nil {
		return err
	}
	if lock.Idev.Shells.CapacitorCLI == "" || lock.Idev.Shells.CordovaCLI == "" {
		return errors.New("lock: shell CLI pins are empty")
	}
	if err := validateGlibc(lock.Idev.Glibc); err != nil {
		return err
	}
	return validateRuntime(lock.Runtime)
}
