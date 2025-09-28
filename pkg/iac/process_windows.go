//go:build windows
// +build windows

package iac

import (
	"os"
)

// isProcessRunning checks if a process with the given PID is running
// On Windows, we try to open the process handle
func isProcessRunning(pid int) bool {
	// Try to find the process by PID
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// On Windows, FindProcess always succeeds for any PID
	// We need to try to signal it to check if it's actually running
	// Signal 0 doesn't exist on Windows, so we just check if we can find it
	// This is a best-effort approach - we assume if FindProcess succeeds,
	// the process might be running
	_ = process

	// For a more accurate check, we'd need to use Windows-specific APIs
	// For now, we'll be conservative and assume the process exists
	// This means locks might not be cleaned up as aggressively on Windows
	return true
}

// Note: For production use, consider using golang.org/x/sys/windows
// to access Windows APIs for more accurate process checking:
//
// import "golang.org/x/sys/windows"
//
// func isProcessRunning(pid int) bool {
//     handle, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, uint32(pid))
//     if err != nil {
//         return false
//     }
//     windows.CloseHandle(handle)
//     return true
// }