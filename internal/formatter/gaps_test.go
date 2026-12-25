package formatter_test

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter"
	"github.com/coderaiser/go-tape/internal/stream"
)

func rendered(format string) string {
	out := &strings.Builder{}
	d := formatter.New(format, out, 1)
	d.Start()
	d.Emit(stream.Event{Type: stream.TypeTest, Test: "a: b"})
	d.Emit(stream.Event{Type: stream.TypeFail, Test: "a: b", Count: 1, Message: "should equal", Operator: "equal", Output: "- 1\n+ 2\n", At: "/a_test.go:1", ErrorStack: "Error: should equal"})
	d.Emit(stream.Event{Type: stream.TypeTestEnd, Test: "a: b", Count: 1, Total: 1, Failed: 1, Fail: true})
	d.End(0, 1, 0)
	return out.String()
}

func TestGapsFormats(t *testing.T) {
	t.Setenv("CI", "1")
	lines := rendered("json-lines")
	short := rendered("short")
	t.Setenv("TAPE_JSON_LINES_FAIL", "1")
	onlyFailures := rendered("json-lines")

	Test(t, "formatter: CI does not override -f", func(t *T) {
		t.Match(lines, `"errorStack":"Error: should equal"`)
	})
	Test(t, "formatter: short has no stack", func(t *T) {
		t.NotMatch(short, "stack:")
	})
	Test(t, "formatter: TAPE_JSON_LINES_FAIL drops the test lines", func(t *T) {
		t.NotMatch(onlyFailures, `"total"`)
	})
}

func TestOperatorLocation(t *testing.T) {
	out := &strings.Builder{}
	d := formatter.New("tap", out, 1)
	d.Emit(stream.Event{Type: stream.TypeFail, Test: "a: b", Count: 1, At: "Object.ok (file:///t.go:1)"})

	Test(t, "formatter: an operator location keeps its name", func(t *T) {
		t.Match(out.String(), "at Object.ok")
		t.End()
	})
}
