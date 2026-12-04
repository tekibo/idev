package system

import (
	"os"
	"runtime"
)

func linuxCheck() Check {
	check := hostCheck("host.linux", "the host image provides Linux; idev does not replace it")
	if runtime.GOOS != "linux" {
		check.Status = StatusMissing
		check.Detail = "found " + runtime.GOOS + "/" + runtime.GOARCH + ", need linux"
		return check
	}
	check.Detail = "linux/" + runtime.GOARCH
	return check
}

func archCheck() Check {
	check := hostCheck("host.arch", "the host image provides x86_64 or aarch64")
	switch runtime.GOARCH {
	case "amd64", "arm64":
		check.Detail = runtime.GOARCH
	default:
		check.Status = StatusMissing
		check.Detail = "found " + runtime.GOARCH + ", need amd64 or arm64"
	}
	return check
}

func glibcCheck() Check {
	check := hostCheck("host.glibc", "the host image provides glibc; idev does not install it")
	version, path := glibcProbe()
	if path == "" {
		check.Status = StatusMissing
		check.Detail = "glibc loader not found under /lib, /lib64 or /usr/lib"
		return check
	}
	if version == "" {
		check.Detail = path
		return check
	}
	check.Detail = version + " (" + path + ")"
	return check
}

func shellCheck() Check {
	check := hostCheck("host.shell", "the host image provides /bin/sh")
	info, err := os.Stat("/bin/sh")
	if err != nil {
		check.Status = StatusMissing
		check.Detail = "/bin/sh is missing"
		return check
	}
	if info.Mode()&0111 == 0 {
		check.Status = StatusMissing
		check.Detail = "/bin/sh is not executable"
		return check
	}
	check.Detail = "/bin/sh"
	return check
}

func coreutilsCheck() Check {
	check := hostCheck("host.coreutils", "the host image provides coreutils; idev does not bundle it")
	missing := missingCommands(coreutils)
	if len(missing) == 0 {
		check.Detail = "coreutils commands found on PATH"
		return check
	}
	check.Status = StatusMissing
	check.Detail = "missing: " + join(missing)
	return check
}

func usbCheck() Check {
	check := hostCheck("host.usb", "the host grants USB access; idev does not create a privileged helper")
	if _, err := os.Stat("/sys/bus/usb/devices"); err != nil {
		check.Status = StatusMissing
		check.Detail = "USB subsystem not found at /sys/bus/usb/devices"
		return check
	}
	entries, err := os.ReadDir("/dev/bus/usb")
	if err != nil {
		check.Status = StatusMissing
		check.Detail = "cannot read /dev/bus/usb: " + err.Error()
		return check
	}
	if len(entries) == 0 {
		check.Detail = "/dev/bus/usb is present; no device connected"
		return check
	}
	check.Detail = "/dev/bus/usb is accessible"
	return check
}

func hostCheck(id, hint string) Check {
	return Check{
		ID:        id,
		Class:     ClassHost,
		Status:    StatusOK,
		FixableBy: FixHost,
		Hint:      hint,
		Critical:  true,
	}
}
