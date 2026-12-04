package cli

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/manager"
)

func printDoctor(report manager.DoctorReport) {
	fmt.Printf("idev %s\n", report.Version)
	fmt.Printf("home:    %s\n", report.Home)
	if report.HostFloor != nil {
		fmt.Printf("host:    %s\n", report.HostFloor.Host)
	}
	fmt.Printf("distro:  %s\n", report.Distro)
	lastClass := ""
	for _, check := range report.Checks {
		if check.Class != lastClass {
			fmt.Printf("\n%s:\n", classLabel(check.Class))
			lastClass = check.Class
		}
		status := doctorStatus(check)
		label := doctorLabel(check.ID)
		if check.Version != "" {
			label += " " + check.Version
		}
		fmt.Printf("  %-4s %s\n", status, label)
		if status == "ok" {
			continue
		}
		detail := check.Detail
		if detail == "" {
			detail = check.Hint
		}
		if detail != "" {
			fmt.Printf("       %s\n", detail)
		}
	}
	if next := doctorNext(report); next != "" {
		fmt.Printf("\nnext: %s\n", next)
	}
}

func classLabel(class string) string {
	if class == "" {
		return class
	}
	return strings.ToUpper(class[:1]) + class[1:]
}

func doctorStatus(check manager.DoctorCheck) string {
	if check.OK() {
		return "ok"
	}
	if check.Status == "warn" {
		return "WARN"
	}
	if check.Critical {
		return "FAIL"
	}
	return "WARN"
}

func doctorNext(report manager.DoctorReport) string {
	if report.HostFloor != nil && !report.HostFloor.OK {
		return "idev system plan"
	}
	for _, check := range report.Checks {
		if check.OK() {
			continue
		}
		if check.Hint != "" {
			return check.Hint
		}
	}
	return "idev next"
}
