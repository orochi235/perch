package files

import (
	"errors"
	"os"
)

// Stage writes body to a new file in dir, readable by all, and returns its path,
// for the caller to rename into place or remove. It leaves none behind when it
// fails. pattern names it as os.CreateTemp has it.
func Stage(dir, pattern string, body []byte) (path string, err error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	_, err = f.Write(body)
	if err := errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		return "", errors.Join(err, os.Remove(f.Name()))
	}
	return f.Name(), nil
}
