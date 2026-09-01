//go:build !windows

package main

import (
	"fmt"
	"syscall"
	"time"
)

// printSyscallStat prints low-level file system information using syscall.
func printSyscallStat(path string) {
	var stat syscall.Stat_t
	err := syscall.Stat(path, &stat)
	if err != nil {
		fmt.Printf("Error getting syscall stat: %v\n", err)
		return
	}
	fmt.Printf("Inode: %d\n", stat.Ino)
	fmt.Printf("Device: %d\n", stat.Dev)
	fmt.Printf("Links: %d\n", stat.Nlink)
	fmt.Printf("UID: %d\n", stat.Uid)
	fmt.Printf("GID: %d\n", stat.Gid)
	fmt.Printf("Size: %d\n", stat.Size)
	fmt.Printf("Access time: %s\n", time.Unix(stat.Atim.Sec, stat.Atim.Nsec))
	fmt.Printf("Modify time: %s\n", time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec))
	fmt.Printf("Change time: %s\n", time.Unix(stat.Ctim.Sec, stat.Ctim.Nsec))
}
