//go:build !windows
// +build !windows

package iac

import "syscall"

// isProcessRunning checks if a process with the given PID is running
// On Unix systems, we can use syscall.Kill with signal 0
func isProcessRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil
}