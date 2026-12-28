package syschk

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"sysup-notifier/internal/utils/logger"
)

// debianReleaseUpdate compares major versions using the local distro-info data.
// ID_LIKE=debian also matches derivatives with independent release schedules.
func debianReleaseUpdate(releaseFile string) string {
	release, ok := readOSRelease(releaseFile)
	if !ok || release["ID"] != "debian" {
		return ""
	}
	current, err := strconv.Atoi(release["VERSION_ID"])
	if err != nil || current <= 0 {
		// Testing and unstable need not have a numeric VERSION_ID.
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "debian-distro-info", "--stable", "--release").Output()
	if err != nil {
		logger.Warn("Cannot check Debian stable (requires distro-info): %v", err)
		return ""
	}
	stable, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || stable <= current {
		return ""
	}
	return "Debian " + strconv.Itoa(stable)
}
