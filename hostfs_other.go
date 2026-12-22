//go:build !windows

package exiftool

import perlfs "github.com/goccy/go-perl/fs"

// newHostFS returns the filesystem the guest sees: the host's own.
func newHostFS() perlfs.FS { return perlfs.NewHostFS() }

// guestPath returns the path the guest knows a host path by.
func guestPath(hostPath string) (string, error) { return hostPath, nil }
