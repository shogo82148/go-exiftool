package exiftool_test

import (
	"path/filepath"
	"testing"
)

func TestExtractDirectoryTag(t *testing.T) {
	et := newET(t)
	path, err := filepath.Abs("testdata/Canon.jpg")
	if err != nil {
		t.Fatal(err)
	}
	f, err := et.Extract(path)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	want := filepath.ToSlash(filepath.Dir(path))
	if d, ok := f.Get("Directory"); !ok || d.Print != want {
		t.Errorf("Directory = %q ok=%v, want %q", d.Print, ok, want)
	}
}
