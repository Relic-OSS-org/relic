//go:build !windows

// Package disk reports free space for the volume holding the library.
package disk

import "syscall"

// Free returns the bytes available to unprivileged users at path.
func Free(path string) (free, total int64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize), true
}
