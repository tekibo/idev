package doctor

import (
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

// kmpCheck reports the Kotlin Multiplatform scripts and the external JDK the
// Gradle build needs. idev never installs a JDK or Gradle: the JDK on PATH
// and the project's Gradle wrapper are the only prerequisites outside setup.
func kmpCheck(cfg config.Config, runner execx.Runner) Check {
	script := cfg.Path("kmp", "build-framework.sh")
	app := cfg.Path("kmp", "build-app.sh")
	check := Check{
		ID:        "private.kmp",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --flow kmp",
	}
	if !config.IsExec(script) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + script
		return check
	}
	check.Status = system.StatusOK
	check.Detail = script
	if !config.IsExec(app) {
		check.Status = system.StatusWarn
		check.Detail = script + "\nbuild-app.sh is missing: run idev setup --flow kmp"
		return check
	}
	output, err := runner.Output(execx.Command{
		Name: "sh", Args: []string{"-c", "java -version 2>&1"},
	})
	if err != nil {
		check.Status = system.StatusWarn
		check.FixableBy = system.FixUser
		check.Hint = "install a JDK and put java on PATH; idev does not install it"
		check.Detail = "no JDK on PATH: the Kotlin/Gradle build needs one (the only external KMP prerequisite)"
		return check
	}
	check.Version = "JDK " + javaVersion(string(output))
	return check
}

func javaVersion(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if _, rest, ok := strings.Cut(line, `version "`); ok {
			version, _, _ := strings.Cut(rest, `"`)
			return version
		}
	}
	first, _, _ := strings.Cut(strings.TrimSpace(output), "\n")
	return first
}
