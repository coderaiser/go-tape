package formatter_json_lines_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter_json_lines"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestGaps(t *testing.T) {
	f := formatter_json_lines.New(1)
	f.Stop(7)
	skipped := f.Event(stream.Event{Type: stream.TypeTestEnd, Skipped: true})
	end := f.End(1, 0, 0)

	Test(t, "formatter-json-lines: a skip has no line", func(t *T) {
		t.Equal(skipped, "")
	})
	Test(t, "formatter-json-lines: stop", func(t *T) {
		t.Match(end, `"count":7`)
	})
}
