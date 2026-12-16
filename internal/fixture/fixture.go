// Package fixture loads device trees recorded with scripts/capture-fixture.sh, for tests.
//
// A fixture is a txtar archive whose member paths are relative to / (sys/..., etc/..., var/...). A member "X.errno"
// containing EAGAIN or ENODATA records a file that exists on the device but fails to read: reading X from the loaded
// filesystem returns that errno.
package fixture

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing/fstest"

	"golang.org/x/tools/txtar"
)

const errnoSuffix = ".errno"

var errnos = map[string]syscall.Errno{"EAGAIN": syscall.EAGAIN, "ENODATA": syscall.ENODATA}

// Load reads the txtar archive at path into a read-only filesystem.
func Load(path string) (fs.FS, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	files := fstest.MapFS{}
	failing := map[string]syscall.Errno{}
	for _, f := range txtar.Parse(data).Files {
		if name, ok := strings.CutSuffix(f.Name, errnoSuffix); ok {
			code := strings.TrimSpace(string(f.Data))
			errno, known := errnos[code]
			if !known {
				return nil, fmt.Errorf("%s: %s: unknown errno %q", path, f.Name, code)
			}
			failing[name] = errno
			files[name] = &fstest.MapFile{} // still listed, like on the device
			continue
		}
		files[f.Name] = &fstest.MapFile{Data: f.Data}
	}
	return &errnoFS{files: files, failing: failing}, nil
}

type errnoFS struct {
	files   fstest.MapFS
	failing map[string]syscall.Errno
}

func (e *errnoFS) Open(name string) (fs.File, error) {
	if errno, ok := e.failing[name]; ok {
		return nil, &fs.PathError{Op: "read", Path: name, Err: errno}
	}
	return e.files.Open(name)
}
