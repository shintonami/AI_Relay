//go:build !windows

package main

import "os"

func createKeyFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

func keyFilePrivate(_ *os.File, info os.FileInfo) bool {
	return info.Mode().Perm()&0077 == 0
}
