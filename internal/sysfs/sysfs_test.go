package sysfs

import (
	"io/fs"
	"syscall"
	"testing"
	"testing/fstest"
)

func TestReadStringTrimsNULAndNewline(t *testing.T) {
	fsys := fstest.MapFS{"model": {Data: []byte("NVIDIA Jetson\x00\n")}}
	got, err := ReadString(fsys, "model")
	if err != nil || got != "NVIDIA Jetson" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadIntParses(t *testing.T) {
	fsys := fstest.MapFS{"temp": {Data: []byte("45812\n")}}
	got, err := ReadInt(fsys, "temp")
	if err != nil || got != 45812 {
		t.Fatalf("got %d, %v", got, err)
	}
}

func TestReadIntRejectsGarbage(t *testing.T) {
	fsys := fstest.MapFS{"temp": {Data: []byte("n/a\n")}}
	if _, err := ReadInt(fsys, "temp"); err == nil {
		t.Fatal("want error")
	}
}

func TestIsUnavailable(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{&fs.PathError{Op: "read", Path: "x", Err: syscall.EAGAIN}, true},
		{&fs.PathError{Op: "read", Path: "x", Err: syscall.ENODATA}, true},
		{&fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}, false},
		{nil, false},
	} {
		if got := IsUnavailable(tc.err); got != tc.want {
			t.Errorf("IsUnavailable(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}
