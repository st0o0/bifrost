//go:build linux

package main

import "golang.org/x/sys/unix"

// hasCapability reports whether the process holds capability c in its
// effective set. It is used to turn a missing NET_ADMIN or NET_RAW into one
// clear startup error instead of an opaque netlink or probe failure.
func hasCapability(c uint) bool {
	hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var data [2]unix.CapUserData
	if err := unix.Capget(&hdr, &data[0]); err != nil {
		return false
	}
	return data[c/32].Effective&(1<<(c%32)) != 0
}
