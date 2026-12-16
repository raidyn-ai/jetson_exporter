// Package packaging holds the Debian maintainer scripts; this test runs them against fake system commands.
package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// run executes script with args, with systemctl, getent, useradd and usermod replaced by fakes that log their calls.
// getent finds the user and both groups when exists is true.
func run(t *testing.T, script string, exists bool, args ...string) []string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	fake := "#!/bin/sh\necho \"$(basename \"$0\") $*\" >> " + log + "\n"
	for _, name := range []string{"systemctl", "useradd", "usermod"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	getent := fake + "exit 1\n"
	if exists {
		getent = fake + "exit 0\n"
	}
	if err := os.WriteFile(filepath.Join(bin, "getent"), []byte(getent), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", script, args, err, out)
	}
	data, _ := os.ReadFile(log)
	var calls []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" && !strings.HasPrefix(l, "getent") {
			calls = append(calls, l)
		}
	}
	return calls
}

func has(calls []string, want string) bool {
	for _, c := range calls {
		if c == want {
			return true
		}
	}
	return false
}

func TestPostinstFreshInstallEnablesService(t *testing.T) {
	calls := run(t, "postinstall.sh", false, "configure", "")
	if !has(calls, "systemctl enable --now jetson_exporter.service") {
		t.Errorf("fresh install doesn't enable the service: %v", calls)
	}
}

func TestPostinstUpgradeKeepsAdminChoice(t *testing.T) {
	calls := run(t, "postinstall.sh", true, "configure", "0.1.0")
	if has(calls, "systemctl enable --now jetson_exporter.service") {
		t.Errorf("upgrade re-enables the service: %v", calls)
	}
	if !has(calls, "systemctl try-restart jetson_exporter.service") {
		t.Errorf("upgrade doesn't restart a running service: %v", calls)
	}
}

func TestPrermUpgradeLeavesServiceEnabled(t *testing.T) {
	if calls := run(t, "preremove.sh", true, "upgrade", "0.2.0"); len(calls) != 0 {
		t.Errorf("prerm upgrade touches the service: %v", calls)
	}
}

func TestPrermRemoveDisablesService(t *testing.T) {
	calls := run(t, "preremove.sh", true, "remove")
	if !has(calls, "systemctl disable --now jetson_exporter.service") {
		t.Errorf("remove doesn't disable the service: %v", calls)
	}
}
