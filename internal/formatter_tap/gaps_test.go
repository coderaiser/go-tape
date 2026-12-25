package formatter_tap_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter_tap"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestGaps(t *testing.T) {
	f := formatter_tap.New()
	f.Stop(3)
	start := f.Start()
	name := f.Event(stream.Event{Type: stream.TypeTest, Test: "a: b"})
	output := f.Event(stream.Event{Type: stream.TypeOutput, Output: "log"})
	end := f.End(1, 0, 0)

	Test(t, "formatter-tap: version and name and output", func(t *T) {
		t.Equal(start+name+output, "TAP version 13\n# a: b\nlog\n")
	})
	Test(t, "formatter-tap: stop", func(t *T) {
		t.Match(end, "# tests 3")
	})
	Test(t, "formatter-tap: message", func(t *T) {
		t.Equal(formatter_tap.Message(stream.Event{Message: "m"}), "m")
	})
	Test(t, "formatter-tap: values", func(t *T) {
		t.DeepEqual([]string{formatter_tap.Value(1), formatter_tap.Value(func() {})}[0], "1")
	})
}

func TestOutputPlain(t *testing.T) {
	Test(t, "formatter-tap: an output with no diff stays", func(t *T) {
		t.Equal(formatter_tap.Output("plain"), "plain")
		t.End()
	})
}
