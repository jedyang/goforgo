//go:build windows

package main

import (
	"fmt"
	"os"
)

// printSyscallStat is a Windows fallback — Unix-specific syscall.Stat_t is unavailable.
// Windows file metadata is queried via os.FileInfo (already shown above).
func printSyscallStat(path string) {
	info, err := os.Stat(path)
	if err != nil {
		fmt.Printf("Error getting stat: %v\n", err)
		return
	}
	fmt.Printf("Name: %s\n", info.Name())
	fmt.Printf("Size: %d\n", info.Size())
	fmt.Printf("Mode: %s\n", info.Mode())
	fmt.Printf("ModTime: %s\n", info.ModTime())
	fmt.Println("Note: Inode/UID/GID are Unix-specific, not available on Windows.")
}
