//go:build unix

package probe

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// openRegularInRootNoFollow opens a fixed relative path inside rootDir by walking each
// component with openat(O_NOFOLLOW | O_NONBLOCK | O_CLOEXEC), without following symlinks
// on rootDir's final component or any relative component and without blocking on special files.
func openRegularInRootNoFollow(rootDir string, parts ...string) (*os.File, error) {
	cleanRoot := filepath.Clean(rootDir)
	if cleanRoot == "" || !filepath.IsAbs(cleanRoot) || len(parts) == 0 {
		return nil, errors.New("invalid log root")
	}
	const stepFlags = unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK
	fd, err := unix.Open(cleanRoot, stepFlags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	for i, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsRune(part, '/') || strings.ContainsRune(part, 0) {
			_ = unix.Close(fd)
			return nil, errors.New("invalid log path component")
		}
		flags := stepFlags
		if i < len(parts)-1 {
			flags |= unix.O_DIRECTORY
		}
		next, err := unix.Openat(fd, part, flags, 0)
		_ = unix.Close(fd)
		if err != nil {
			return nil, err
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), filepath.Join(append([]string{cleanRoot}, parts...)...)), nil
}
