//go:build !windows

package wrapper

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Issue #19: a killed child must take its own children with it, as the
// Windows Job Object does.
func TestKillChildTree_KillsGrandchildren(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 60 & echo $!; wait")
	setChildAttrs(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	grandchild, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}

	killChildTree(cmd.Process)
	_ = cmd.Wait()

	// The orphaned sleep is reaped by init, which can take a moment.
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if !isProcessRunning(grandchild) {
			return
		}
	}
	t.Fatalf("grandchild %d survived killChildTree", grandchild)
}

// psField is the macOS path for parent and exe lookups (there is no /proc).
func TestPsField_ParentAndCommand(t *testing.T) {
	if got := psField(os.Getpid(), "ppid="); got != strconv.Itoa(os.Getppid()) {
		t.Errorf("ppid = %q, want %d", got, os.Getppid())
	}
	if got := psField(os.Getpid(), "comm="); got == "" {
		t.Error("comm is empty")
	}
}
