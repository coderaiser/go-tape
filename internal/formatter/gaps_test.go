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
	short := rendered("short")
	Test(t, "formatter: short has no stack", func(t *T) {
		t.NotMatch(short, "stack:")
	})

}
