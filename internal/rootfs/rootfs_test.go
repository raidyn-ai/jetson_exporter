package rootfs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// On JetPack, /etc/nvpmodel.conf is an absolute symlink. Under --path.root=/host it must resolve to
// /host/etc/nvpmodel/..., not to the container's own /etc.
func TestAbsoluteSymlinkStaysUnderRoot(t *testing.T) {
	root := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(root, "etc/nvpmodel"), 0o755))
	must(t, os.WriteFile(filepath.Join(root, "etc/nvpmodel/nvpmodel_p3834_0008.conf"), []byte("< POWER_MODEL ID=1 NAME=120W >\n"), 0o644))
	must(t, os.Symlink("/etc/nvpmodel/nvpmodel_p3834_0008.conf", filepath.Join(root, "etc/nvpmodel.conf")))

	b, err := fs.ReadFile(New(root), "etc/nvpmodel.conf")
	if err != nil || string(b) != "< POWER_MODEL ID=1 NAME=120W >\n" {
		t.Fatalf("got %q, %v", b, err)
	}
}

// sysfs links are relative (../../devices/...); globbing and reading through them must keep working.
func TestRelativeSymlinkDirectory(t *testing.T) {
	root := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(root, "sys/devices/virtual/thermal/thermal_zone0"), 0o755))
	must(t, os.WriteFile(filepath.Join(root, "sys/devices/virtual/thermal/thermal_zone0/temp"), []byte("41000\n"), 0o644))
	must(t, os.MkdirAll(filepath.Join(root, "sys/class/thermal"), 0o755))
	must(t, os.Symlink("../../devices/virtual/thermal/thermal_zone0", filepath.Join(root, "sys/class/thermal/thermal_zone0")))

	fsys := New(root)
	zones, err := fs.Glob(fsys, "sys/class/thermal/thermal_zone*")
	if err != nil || len(zones) != 1 {
		t.Fatalf("glob: %v %v", zones, err)
	}
	if b, err := fs.ReadFile(fsys, "sys/class/thermal/thermal_zone0/temp"); err != nil || string(b) != "41000\n" {
		t.Fatalf("got %q, %v", b, err)
	}
}

func TestSymlinkLoopFails(t *testing.T) {
	root := t.TempDir()
	must(t, os.Symlink("/a", filepath.Join(root, "a")))
	if _, err := fs.ReadFile(New(root), "a"); err == nil {
		t.Fatal("want an error for a symlink loop")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Files are read with plain blocking reads, outside Go's poller: sysfs attributes are pollable, and a thermal zone that
// returns EAGAIN would otherwise park the reading goroutine forever (seen on AGX Orin's cv zones).
func TestReadFileIsReadFileFS(t *testing.T) {
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "temp"), []byte("41000\n"), 0o644))
	rfs, ok := New(root).(fs.ReadFileFS)
	if !ok {
		t.Fatal("rootfs doesn't implement fs.ReadFileFS, so fs.ReadFile goes through os.File and the poller")
	}
	if b, err := rfs.ReadFile("temp"); err != nil || string(b) != "41000\n" {
		t.Fatalf("got %q, %v", b, err)
	}
	if _, err := rfs.ReadFile("missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}
}

func TestOpenRootSlash(t *testing.T) {
	if _, ok := New("/").(fs.ReadFileFS); !ok {
		t.Fatal("/ must use the same blocking reads")
	}
}
