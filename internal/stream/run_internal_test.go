package stream

import (
	"os"
	"os/exec"
	"testing"
)

// TestStreamRunStdoutPipeError covers the StdoutPipe failure branch of Run,
// which is unreachable through the public API. It swaps the execCommand seam
// (declared in stream.go) for a command whose Stdout is already set.
func TestStreamRunStdoutPipeError(t *testing.T) {
	old := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(name, args...)
		cmd.Stdout = os.Stderr // pre-set → StdoutPipe must fail
		return cmd
	}
	defer func() { execCommand = old }()

	_, err := Run(0, "version")
	if err == nil {
		t.Fatal("expected StdoutPipe error")
	}
}

func TestStartReportsFailedGo(t *testing.T) {
	ch, err := Start(0, nil, "no-such-command")
	if err != nil {
		t.Fatal(err)
	}
	types := ""
	for e := range ch {
		types += e.Type
	}
	if types != TypePackageError {
		t.Fatalf("expected %s, got %q", TypePackageError, types)
	}
}

func TestStartKeepsTheExitCodeOfHooks(t *testing.T) {
	old := execCommand
	execCommand = func(string, ...string) *exec.Cmd {
		return exec.Command("sh", "-c", `printf '%s\n' '{"Action":"output","Package":"p","Output":"TAPE_EXIT:3\n"}'; exit 1`)
	}
	defer func() { execCommand = old }()

	ch, err := Start(0, nil)
	if err != nil {
		t.Fatal(err)
	}
	types := ""
	for e := range ch {
		types += e.Type
	}
	if types != TypeExit {
		t.Fatalf("expected %s, got %q", TypeExit, types)
	}
}
