package syschk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDebianReleaseUpdate(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	release := filepath.Join(dir, "os-release")
	if err := os.WriteFile(release, []byte("ID=debian\nVERSION_ID=\"12\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := debianReleaseUpdate(release); got != "" {
		t.Fatalf("missing distro-info returned %q", got)
	}

	// No network or package manager is needed to exercise the command line.
	const script = `#!/bin/sh
[ "$*" = "--stable --release" ] || exit 1
echo "$TEST_STABLE"
`
	if err := os.WriteFile(filepath.Join(dir, "debian-distro-info"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, id, current, stable, want string
	}{
		{"upgrade", "debian", "12", "13", "Debian 13"},
		{"numeric comparison", "debian", "9", "10", "Debian 10"},
		{"current", "debian", "13", "13", ""},
		{"newer than stable", "debian", "14", "13", ""},
		{"rolling release", "debian", "", "13", ""},
		{"bad metadata", "debian", "12", "unknown", ""},
		{"derivative", "ubuntu", "10", "13", ""},
		{"raspbian", "raspbian", "12", "13", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data := "ID=" + tt.id + "\nID_LIKE=debian\nVERSION_ID=\"" + tt.current + "\"\n"
			if err := os.WriteFile(release, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TEST_STABLE", tt.stable)
			if got := debianReleaseUpdate(release); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
