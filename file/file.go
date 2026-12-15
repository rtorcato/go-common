// Package file holds file helpers the standard library leaves out: a crash-safe
// write and expansion of a leading "~" to the home directory.
package file

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WriteAtomic writes data to path so readers see either the old file or the
// new one, never a partial write. The temp file sits in path's directory
// (rename can't cross filesystems), is fsynced, chmodded to perm, then renamed
// over path. On any error the temp file is removed and path is untouched.
//
// perm is applied exactly with chmod, so the process umask does not affect it.
// On Windows only the read-only bit is honoured, as with [os.Chmod].
//
// The parent directory is not fsynced, so after a power loss right after the
// rename the new file can still be lost.
//
// If path is a symlink, the rename replaces the link itself and leaves its
// target alone. The parent directory must already exist; a missing one returns
// an error for which errors.Is(err, fs.ErrNotExist) is true.
func WriteAtomic(path string, data []byte, perm fs.FileMode) error {
	return WriteAtomicFunc(path, perm, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// WriteAtomicFunc is [WriteAtomic] for streaming writers (an encoder, a
// template). write receives the temp file; if it returns an error nothing is
// renamed and the temp file is removed. write must not retain the writer after
// it returns.
func WriteAtomicFunc(path string, perm fs.FileMode, write func(io.Writer) error) (err error) {
	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return fmt.Errorf("file: create temp file for %q: %w", path, err)
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if err == nil {
			return
		}
		// Close before remove: Windows refuses to delete an open file.
		if !closed {
			_ = tmp.Close()
		}
		_ = os.Remove(tmpName)
	}()

	if err = tmp.Chmod(perm); err != nil {
		return fmt.Errorf("file: chmod temp file for %q: %w", path, err)
	}
	if err = write(tmp); err != nil {
		return fmt.Errorf("file: write %q: %w", path, err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("file: sync temp file for %q: %w", path, err)
	}
	closed = true
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("file: close temp file for %q: %w", path, err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("file: rename into %q: %w", path, err)
	}
	return nil
}

// ExpandHome expands a leading "~" or "~/" to the directory returned by
// [os.UserHomeDir]. On Windows "~\" is accepted too. Other paths, including
// the empty string, come back unchanged; "~user" returns an error.
func ExpandHome(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}
	rest := path[1:]
	switch {
	case rest == "":
	case rest[0] == '/', runtime.GOOS == "windows" && rest[0] == '\\':
		rest = rest[1:]
	default:
		return "", fmt.Errorf("file: expand %q: %w", path, errUnsupportedUser)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("file: expand %q: %w", path, err)
	}
	if rest == "" {
		return home, nil
	}
	return filepath.Join(home, rest), nil
}

var errUnsupportedUser = errors.New("~user form is not supported")
