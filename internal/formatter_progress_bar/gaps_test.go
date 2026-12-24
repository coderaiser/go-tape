package formatter_progress_bar_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter_progress_bar"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestGaps(t *testing.T) {
	t.Setenv("TAPE_PROGRESS_BAR", "0")
	f := formatter_progress_bar.New(1)
	f.Stop(9)
	start := f.Start()
	output := f.Event(stream.Event{Type: stream.TypeOutput, Output: "log"})
	other := f.Event(stream.Event{Type: stream.TypeTest})
	position := formatter_progress_bar.Position(stream.Event{Block: 4})
	end := f.End(1, 0, 0)

	Test(t, "formatter-progress-bar: version and output", func(t *T) {
		t.Equal(start+output+other, "TAP version 13\nlog\n")
	})
	Test(t, "formatter-progress-bar: position", func(t *T) {
		t.Equal(position, 4)
	})
	Test(t, "formatter-progress-bar: stop", func(t *T) {
		t.Match(end, "# tests 9")
	})
}

func TestGapsSilence(t *testing.T) {
	t.Setenv("TAPE_PROGRESS_BAR", "1")
	f := formatter_progress_bar.New(1)
	f.Silence("0")
	output := f.Event(stream.Event{Type: stream.TypeTestEnd, Test: "a", Count: 1, Total: 1})

	Test(t, "formatter-progress-bar: a silent bar writes nothing", func(t *T) {
		t.Equal(output, "")
	})
}
