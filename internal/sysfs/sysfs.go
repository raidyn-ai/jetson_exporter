// Package sysfs reads the small text files that sysfs, procfs and /etc expose.
package sysfs

import (
	"errors"
	"io/fs"
	"strconv"
	"strings"
	"syscall"
)

// ReadString returns the content of name with surrounding whitespace and NUL bytes trimmed.
func ReadString(fsys fs.FS, name string) (string, error) {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return "", err
	}
	return strings.Trim(string(b), " \t\r\n\x00"), nil
}

// ReadInt returns the content of name as a decimal integer.
func ReadInt(fsys fs.FS, name string) (int64, error) {
	s, err := ReadString(fsys, name)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(s, 10, 64)
}

// IsUnavailable reports whether err is an expected "no value right now" state of a sensor, such as a thermal zone of
// a powered-down GPU (EAGAIN). Those are not failures and aren't logged.
func IsUnavailable(err error) bool {
	return errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.ENODATA)
}
