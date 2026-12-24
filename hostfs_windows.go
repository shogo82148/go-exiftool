package exiftool

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	perlfs "github.com/goccy/go-perl/fs"
)

// go-perl's NewHostFS puts "/" in front of every guest path, which makes
// "/C:/dir" out of "C:/dir": not a valid Windows path. driveFS serves such
// names from the drive they start with instead, so the guest can reach every
// drive. It is read-only, which is all that extracting metadata needs.
type driveFS struct{}

var _ perlfs.FS = driveFS{}

// newHostFS returns the filesystem the guest sees: the host's drives, each a
// directory of the root ("/C:/...").
func newHostFS() perlfs.FS { return driveFS{} }

// guestPath returns the path the guest knows a host path by. The result has no
// leading slash ("C:/dir/file"), so that tags such as Directory show a normal
// Windows path; the guest's working directory is "/", where it resolves.
func guestPath(hostPath string) (string, error) {
	abs, err := filepath.Abs(hostPath)
	if err != nil {
		return "", err
	}
	if !hasDrive(abs) {
		return "", fmt.Errorf("path %q is not on a drive", hostPath)
	}
	return filepath.ToSlash(abs), nil
}

func hasDrive(p string) bool {
	return len(p) >= 2 && p[1] == ':' && len(filepath.VolumeName(p)) == 2
}

// hostPath returns the host path of name, a guest path without its leading
// slash.
func (driveFS) hostPath(op, name string) (string, error) {
	switch {
	case name == "" || name == ".":
		// The guest's root has no counterpart; the current drive's root
		// stands in for it as a directory that exists.
		return `\`, nil
	case !hasDrive(name):
		return "", &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
	case len(name) == 2:
		// "C:" alone is the working directory of the drive, not its root.
		return name + `\`, nil
	}
	return strings.ReplaceAll(name, "/", `\`), nil
}

func (d driveFS) OpenFile(name string, flag int, perm os.FileMode) (perlfs.File, error) {
	if flag&(os.O_WRONLY|os.O_RDWR|os.O_CREATE|os.O_TRUNC|os.O_APPEND) != 0 {
		return nil, readOnly("open", name)
	}
	p, err := d.hostPath("open", name)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p, flag, perm)
	if err != nil {
		return nil, err // not f: a nil *os.File in a File is not nil
	}
	return f, nil
}

func (d driveFS) Stat(name string) (os.FileInfo, error) {
	p, err := d.hostPath("stat", name)
	if err != nil {
		return nil, err
	}
	return os.Stat(p)
}

func (d driveFS) Lstat(name string) (os.FileInfo, error) {
	p, err := d.hostPath("lstat", name)
	if err != nil {
		return nil, err
	}
	return os.Lstat(p)
}

func (d driveFS) Readlink(name string) (string, error) {
	p, err := d.hostPath("readlink", name)
	if err != nil {
		return "", err
	}
	target, err := os.Readlink(p)
	if err != nil {
		return "", err
	}
	target = filepath.ToSlash(target)
	if hasDrive(target) {
		target = "/" + target // absolute for the guest, too
	}
	return target, nil
}

func (driveFS) Close() error { return nil }

func readOnly(op, name string) error {
	return &fs.PathError{Op: op, Path: name, Err: fs.ErrPermission}
}

func (driveFS) Mkdir(name string, _ os.FileMode) error     { return readOnly("mkdir", name) }
func (driveFS) Chmod(name string, _ os.FileMode) error     { return readOnly("chmod", name) }
func (driveFS) Chown(name string, _, _ int) error          { return readOnly("chown", name) }
func (driveFS) Lchown(name string, _, _ int) error         { return readOnly("lchown", name) }
func (driveFS) Chtimes(name string, _, _ time.Time) error  { return readOnly("chtimes", name) }
func (driveFS) Lchtimes(name string, _, _ time.Time) error { return readOnly("lchtimes", name) }
func (driveFS) Unlink(name string) error                   { return readOnly("unlink", name) }
func (driveFS) Rmdir(name string) error                    { return readOnly("rmdir", name) }
func (driveFS) Rename(oldName, _ string) error             { return readOnly("rename", oldName) }
func (driveFS) Symlink(_, newName string) error            { return readOnly("symlink", newName) }
func (driveFS) Link(_, newName string) error               { return readOnly("link", newName) }
