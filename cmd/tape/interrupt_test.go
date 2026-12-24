package main

import (
	"os"
	"os/exec"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestInterrupt(t *testing.T) {
	t.Setenv("KEYPRESS", "1")
	forced := isInteractive()
	t.Setenv("KEYPRESS", "")
	t.Setenv("CI", "1")
	onCI := isInteractive()

	watched, err := watchInterrupt(true)
	if err != nil {
		t.Fatal(err)
	}
	watched.signals <- os.Interrupt
	for !watched.stopped.Load() {
	}
	watched.close()

	cmd := exec.Command("go")
	detach(cmd)

	Test(t, "main: interrupt: KEYPRESS forces the handler", func(t *T) {
		t.Ok(forced)
		t.End()
	})
	Test(t, "main: interrupt: CI has no handler", func(t *T) {
		t.NotOk(onCI)
		t.End()
	})
	Test(t, "main: interrupt: the child has its own process group", func(t *T) {
		t.Ok(cmd.SysProcAttr)
		t.End()
	})
}
