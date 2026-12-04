package next

import (
	"github.com/tekibo/idev/internal/manager/doctor"
	"github.com/tekibo/idev/internal/platform/project"
	"github.com/tekibo/idev/internal/platform/system"
)

// kmpToolchainStep surfaces the external JDK when the KMP arm is installed
// but java is not on PATH. idev installs neither the JDK nor Gradle; the
// project's Gradle wrapper is the other prerequisite.
func kmpToolchainStep(checks map[string]doctor.Check, info project.Info) *Step {
	if info.Kind != project.KMP {
		return nil
	}
	check, ok := checks["private.kmp"]
	if !ok || check.Status != system.StatusWarn {
		return nil
	}
	return &Step{
		ID:      "kmp_toolchain",
		Label:   "Kotlin/Gradle toolchain",
		Detail:  check.Detail,
		Command: "idev doctor",
	}
}
