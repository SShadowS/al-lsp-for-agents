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

// Issue #21: the client exits right after SIGTERM, and a write to the now
// broken stdout must not kill the wrapper before stop() is done. Runs this
// test binary as a child whose stdout has no reader; the child exits 7 if
// it survives its writes, and dies of SIGPIPE if watchSignals lets it.
func TestWatchSignals_BrokenStdoutDoesNotKill(t *testing.T) {
	if os.Getenv("WRAPPER_SIGPIPE_CHILD") == "1" {
		watchSignals(make(chan error, 1))
		for i := 0; i < 3; i++ {
			_, _ = os.Stdout.Write([]byte("x\n"))
		}
		os.Exit(7)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r.Close() // no reader: every write is a broken pipe
	cmd := exec.Command(os.Args[0], "-test.run=^TestWatchSignals_BrokenStdoutDoesNotKill$")
	cmd.Env = append(os.Environ(), "WRAPPER_SIGPIPE_CHILD=1")
	cmd.Stdout = w
	err = cmd.Run()
	w.Close()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 7 {
		t.Fatalf("child did not survive writing to a broken stdout: %v (%v)", err, cmd.ProcessState)
	}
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
