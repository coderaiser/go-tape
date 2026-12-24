package formatter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestExternalFormatter(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "tape-formatter-copy"), []byte("#!/bin/sh\ncat\n"), 0o700)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	out := &strings.Builder{}
	d := formatter.New("copy", out, 1)
	d.Start()
	d.Emit(stream.Event{Type: stream.TypeComment, Message: "hi"})
	d.End(1, 0, 0)

	Test(t, "formatter: a custom formatter from PATH gets the events", func(t *T) {
		t.Match(out.String(), `"message":"hi"`)
	})
}
