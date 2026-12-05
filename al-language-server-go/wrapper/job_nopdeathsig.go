//go:build !windows && !linux

package wrapper

import "syscall"

func setPdeathsig(*syscall.SysProcAttr) {}
