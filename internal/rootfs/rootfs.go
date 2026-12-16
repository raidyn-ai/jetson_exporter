// Package rootfs is a read-only fs.FS for another system's root mounted in a directory, such as the host's / at /host
// in a container. Unlike os.DirFS it resolves absolute symlinks under that directory: on JetPack /etc/nvpmodel.conf
// points to /etc/nvpmodel/..., which must mean /host/etc/nvpmodel/..., not the container's /etc.
package rootfs

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

const maxSymlinks = 40 // like the kernel's limit

type rootFS struct{ root string }

// New returns a filesystem rooted at root. Paths and symlink targets never leave root: ".." at the top stays there.
func New(root string) fs.FS { return rootFS{root: root} }

func (r rootFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	resolved, err := r.resolve(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	f, err := os.Open(filepath.Join(r.root, resolved))
	if err != nil {
		if pe, ok := err.(*fs.PathError); ok {
			pe.Path = name
		}
		return nil, err
	}
	return f, nil
}

// resolve returns name relative to the root with every symlink in it resolved under the root.
func (r rootFS) resolve(name string) (string, error) {
	pending := split(name)
	resolved := ""
	for hops := 0; len(pending) > 0; {
		next := path.Join(resolved, pending[0])
		fi, err := os.Lstat(filepath.Join(r.root, next))
		if err != nil || fi.Mode()&fs.ModeSymlink == 0 {
			// Not a link (or missing: let os.Open report it).
			resolved, pending = next, pending[1:]
			continue
		}
		if hops++; hops > maxSymlinks {
			return "", syscall.ELOOP
		}
		target, err := os.Readlink(filepath.Join(r.root, next))
		if err != nil {
			return "", err
		}
		base := resolved // a relative target is relative to the link's directory
		if path.IsAbs(target) {
			base = ""
		}
		pending = append(split(path.Join(base, target)), pending[1:]...)
		resolved = ""
	}
	return resolved, nil
}

// split cleans p relative to the root (dropping "." and any ".." that would climb above it) into its components.
func split(p string) []string {
	var parts []string
	for _, c := range strings.Split(path.Clean("/"+p), "/") {
		if c != "" {
			parts = append(parts, c)
		}
	}
	return parts
}

// ReadFile reads name with blocking open/read/close system calls, bypassing Go's poller. sysfs attributes are
// pollable, so os.File registers them with the poller, and a read that returns EAGAIN (a thermal zone without a value
// right now) would then wait for a readiness event that never comes. Here EAGAIN is returned as an error.
func (r rootFS) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrInvalid}
	}
	resolved, err := r.resolve(name)
	if err != nil {
		return nil, &fs.PathError{Op: "read", Path: name, Err: err}
	}
	fd, err := retry(func() (int, error) {
		return syscall.Open(filepath.Join(r.root, resolved), syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	})
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	defer syscall.Close(fd)
	var data []byte
	buf := make([]byte, 4096)
	for {
		n, err := retry(func() (int, error) { return syscall.Read(fd, buf) })
		if err != nil {
			return nil, &fs.PathError{Op: "read", Path: name, Err: err}
		}
		if n == 0 {
			return data, nil
		}
		data = append(data, buf[:n]...)
	}
}

// retry repeats a system call interrupted by a signal.
func retry(call func() (int, error)) (int, error) {
	for {
		n, err := call()
		if err != syscall.EINTR {
			return n, err
		}
	}
}
