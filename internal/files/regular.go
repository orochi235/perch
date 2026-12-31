package files

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"syscall"
)

// ErrNotRegular is a path that leads to a directory, a pipe or some other thing
// that is not a file with an end.
var ErrNotRegular = errors.New("not a regular file")

// ReadRegular is os.ReadFile for a regular file, or a link to one, and every
// error is an *fs.PathError. Anything else is refused with ErrNotRegular, and
// without waiting: a pipe would block until something wrote to it. It asks what
// it opened rather than the path, so nothing can be swapped in between.
func ReadRegular(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if err := checkRegular(path, info); err != nil {
		return nil, err
	}
	return io.ReadAll(f)
}

// CheckRegular is the error ReadRegular has for what a path leads to, for a file
// that another program reads.
func CheckRegular(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return checkRegular(path, info)
}

func checkRegular(path string, info fs.FileInfo) error {
	if !info.Mode().IsRegular() {
		return &fs.PathError{Op: "read", Path: path, Err: ErrNotRegular}
	}
	return nil
}
