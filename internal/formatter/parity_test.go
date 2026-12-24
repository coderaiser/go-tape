package formatter_test

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter"
)

func stopped(format string) string {
	out := &strings.Builder{}
	d := formatter.New(format, out, 8)
	d.Stop(8)
	d.End(2, 0, 0)
	return out.String()
}

func TestParityStop(t *testing.T) {
	t.Setenv("CI", "")
	tap := stopped("tap")
	bar := stopped("progress-bar")
	lines := stopped("json-lines")

	Test(t, "formatter: stop: tap counts up to the last test", func(t *T) {
		t.Match(tap, "# tests 8\n# pass 2")
		t.End()
	})
	Test(t, "formatter: stop: progress-bar counts up to the last test", func(t *T) {
		t.Match(bar, "# tests 8\n# pass 2")
		t.End()
	})
	Test(t, "formatter: stop: json-lines counts up to the last test", func(t *T) {
		t.Match(lines, `"count":8`)
		t.End()
	})
}
