package exiftool

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGuestPath(t *testing.T) {
	got, err := guestPath(`C:\dir\photo.jpg`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "C:/dir/photo.jpg"; got != want {
		t.Errorf("guestPath = %q, want %q", got, want)
	}
	if got, err := guestPath(`\\server\share\photo.jpg`); err == nil {
		t.Errorf("guestPath of a UNC path = %q, want an error", got)
	}
}

func TestDriveFSHostPath(t *testing.T) {
	for name, want := range map[string]string{
		"":             `\`,
		".":            `\`,
		"C:":           `C:\`,
		"C:/":          `C:\`,
		"C:/dir/a.jpg": `C:\dir\a.jpg`,
		"D:/dir/sub/":  `D:\dir\sub\`,
	} {
		got, err := driveFS{}.hostPath("stat", name)
		if err != nil || got != want {
			t.Errorf("hostPath(%q) = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestDriveFSRead(t *testing.T) {
	fsys := newHostFS()
	defer fsys.Close()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := guestPath(file)
	if err != nil {
		t.Fatal(err)
	}

	for op, stat := range map[string]func(string) (os.FileInfo, error){"Stat": fsys.Stat, "Lstat": fsys.Lstat} {
		if fi, err := stat(name); err != nil {
			t.Errorf("%s: %v", op, err)
		} else if fi.Size() != 5 {
			t.Errorf("%s: size = %d, want 5", op, fi.Size())
		}
	}

	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(file, link); err != nil {
		t.Logf("skipping Readlink of a link: %v", err) // needs a privilege
	} else if target, err := fsys.Readlink(filepath.ToSlash(link)); err != nil || target != "/"+name {
		t.Errorf("Readlink = %q, %v, want %q", target, err, "/"+name)
	}

	// Neither a name without a drive nor a missing file exists.
	for _, name := range []string{"no-drive/a.txt", name + ".missing"} {
		_, statErr := fsys.Stat(name)
		_, lstatErr := fsys.Lstat(name)
		_, readlinkErr := fsys.Readlink(name)
		f, openErr := fsys.OpenFile(name, os.O_RDONLY, 0)
		if f != nil {
			t.Errorf("OpenFile(%q) returned a non-nil File", name)
		}
		for op, err := range map[string]error{"Stat": statErr, "Lstat": lstatErr, "Readlink": readlinkErr, "OpenFile": openErr} {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s(%q) = %v, want ErrNotExist", op, name, err)
			}
		}
	}
}

func TestDriveFSReadOnly(t *testing.T) {
	fsys := newHostFS()
	file := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := guestPath(file)
	if err != nil {
		t.Fatal(err)
	}
	other := name + ".new"

	_, openErr := fsys.OpenFile(name, os.O_RDWR|os.O_TRUNC, 0)
	for op, err := range map[string]error{
		"OpenFile": openErr,
		"Mkdir":    fsys.Mkdir(other, 0o700),
		"Chmod":    fsys.Chmod(name, 0o400),
		"Chown":    fsys.Chown(name, 0, 0),
		"Lchown":   fsys.Lchown(name, 0, 0),
		"Chtimes":  fsys.Chtimes(name, time.Time{}, time.Time{}),
		"Lchtimes": fsys.Lchtimes(name, time.Time{}, time.Time{}),
		"Unlink":   fsys.Unlink(name),
		"Rmdir":    fsys.Rmdir(filepath.ToSlash(filepath.Dir(file))),
		"Rename":   fsys.Rename(name, other),
		"Symlink":  fsys.Symlink(name, other),
		"Link":     fsys.Link(name, other),
	} {
		if !errors.Is(err, fs.ErrPermission) {
			t.Errorf("%s = %v, want ErrPermission", op, err)
		}
	}

	if data, err := os.ReadFile(file); err != nil || string(data) != "hello" {
		t.Errorf("file after refused writes = %q, %v, want it unchanged", data, err)
	}
}
