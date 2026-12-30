//go:build raskur

package main

import (
	"os"
	"runtime/debug"
	"syscall"
)

func init() {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return
	}
	debug.SetMemoryLimit(int64(uint64(info.Totalram) * uint64(info.Unit) / 2))
}
