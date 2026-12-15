//go:build windows

// Package disk reports free space for the volume holding the library.
package disk

import "golang.org/x/sys/windows"

// Free returns the bytes available to the current user at path.
func Free(path string) (free, total int64, ok bool) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, false
	}
	var avail, tot, totFree uint64
	if err := windows.GetDiskFreeSpaceEx(p, &avail, &tot, &totFree); err != nil {
		return 0, 0, false
	}
	return int64(avail), int64(tot), true
}
