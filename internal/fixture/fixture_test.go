package fixture

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func loadArchive(t *testing.T, archive string) fs.FS {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.txtar")
	if err := os.WriteFile(path, []byte(archive), 0o644); err != nil {
		t.Fatal(err)
	}
	fsys, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return fsys
}

func TestLoadErrnoMember(t *testing.T) {
	fsys := loadArchive(t, "-- sys/class/thermal/thermal_zone0/type --\ncv0-thermal\n-- sys/class/thermal/thermal_zone0/temp.errno --\nEAGAIN\n")
	_, err := fs.ReadFile(fsys, "sys/class/thermal/thermal_zone0/temp")
	if !errors.Is(err, syscall.EAGAIN) {
		t.Fatalf("want EAGAIN, got %v", err)
	}
	got, err := fs.Glob(fsys, "sys/class/thermal/thermal_zone*")
	if err != nil || len(got) != 1 {
		t.Fatalf("glob: %v %v", got, err)
	}
}

func TestLoadENODATAMember(t *testing.T) {
	fsys := loadArchive(t, "-- a/b.errno --\nENODATA\n")
	if _, err := fs.ReadFile(fsys, "a/b"); !errors.Is(err, syscall.ENODATA) {
		t.Fatalf("want ENODATA, got %v", err)
	}
}

func TestLoadReadsPlainMember(t *testing.T) {
	fsys := loadArchive(t, "-- sys/class/hwmon/hwmon0/name --\nina3221\n")
	b, err := fs.ReadFile(fsys, "sys/class/hwmon/hwmon0/name")
	if err != nil || string(b) != "ina3221\n" {
		t.Fatalf("got %q, %v", b, err)
	}
}
