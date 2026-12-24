package formatter

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"

	"github.com/coderaiser/go-tape/internal/stream"
)

const externalPrefix = "tape-formatter-"

func Known(name string) bool {
	switch name {
	case "", "tap", "progress-bar", "short", "fail", "time", "json-lines", "debug":
		return true
	}
	_, err := exec.LookPath(externalPrefix + name)
	return err == nil
}

type external struct {
	cmd   *exec.Cmd
	input io.WriteCloser
}

func newExternal(name string, w io.Writer) *external {
	cmd := exec.Command(externalPrefix + name)
	cmd.Stdout = w
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		return &external{}
	}
	return &external{cmd: cmd, input: input}
}

func (f *external) send(value any) {
	if f.input == nil {
		return
	}
	_ = json.NewEncoder(f.input).Encode(value)
}

func (f *external) Event(e stream.Event) string {
	f.send(e)
	return ""
}

func (f *external) End(passed, failed, skipped int) string {
	f.send(map[string]any{"type": stream.TypeEnd, "count": passed + failed, "passed": passed, "failed": failed, "skipped": skipped})
	if f.input != nil {
		_ = f.input.Close()
		_ = f.cmd.Wait()
	}
	return ""
}
