//go:build !windows

package wrapper

import (
	"os"
	"os/exec"
	"syscall"
)

// Unix children do not die with their parent, and there is no Job Object.
// Each child gets its own process group so killChildTree takes any
// grandchildren with it; on Linux the kernel also SIGKILLs it if the wrapper
// itself is SIGKILLed (Pdeathsig, see job_linux.go).
// ponytail: macOS has no Pdeathsig, so a SIGKILLed wrapper still orphans the
// AL server there; it would need a watchdog in the child to close that gap.
func setChildAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	setPdeathsig(cmd.SysProcAttr)
}

func addProcessToJob(process *os.Process) {}

// killChildTree kills the child's whole process group, then the child.
func killChildTree(process *os.Process) {
	if process == nil {
		return
	}
	_ = syscall.Kill(-process.Pid, syscall.SIGKILL)
	_ = process.Kill()
}
