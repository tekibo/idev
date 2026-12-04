package doctor

import (
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/host"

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
	java := host.Probe(runner, cfg.Home, host.Spec{Name: "java", Command: "java", Args: []string{"-version"}})
	if !java.Found {
		check.Status = system.StatusWarn
		check.FixableBy = system.FixUser
		check.Hint = "install a JDK and put java on PATH or set JAVA_HOME; idev does not install it"
		check.Detail = "project toolchain (host) missing: no JDK on PATH or in JAVA_HOME"
		return check
	}
	check.Version = "JDK " + java.Version
	gradle := ""
	if config.IsExec(filepath.Join(cfg.Project, "gradlew")) {
		gradle = filepath.Join(cfg.Project, "gradlew")
	} else {
		gradle = host.Probe(runner, cfg.Home, host.Spec{Name: "gradle", Command: "gradle", Args: []string{"--version"}}).Path
	}
	if gradle == "" {
		check.Status = system.StatusWarn
		check.FixableBy = system.FixUser
		check.Hint = "install Gradle or use the project's ./gradlew; idev does not install Gradle"
		check.Detail = "no Gradle wrapper or gradle on PATH"
		return check
	}
	check.Detail = "project toolchain (host) " + gradle + "; " + check.Version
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
