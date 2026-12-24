package tape

import (
	"os"
	"testing"
)

func TestInterruptState(t *testing.T) {
	path := t.TempDir() + "/stop"
	t.Setenv("TAPE_STOP_FILE", path)
	skipBefore, lastBefore := stopState()
	os.WriteFile(path, nil, 0o600)
	_, first := stopState()
	second, _ := stopState()
	os.Unsetenv("TAPE_STOP_FILE")

	Test(t, "interrupt: no stop file changes nothing", func(t *T) {
		t.Ok(!skipBefore && !lastBefore)
		t.End()
	})
	Test(t, "interrupt: one more test runs", func(t *T) {
		t.Ok(first)
		t.End()
	})
	Test(t, "interrupt: the next tests do not run", func(t *T) {
		t.Ok(second)
		t.End()
	})
}
