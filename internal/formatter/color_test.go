package formatter

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestColor(t *testing.T) {
	out := &strings.Builder{}
	d := New("tap", out, 1)
	d.color = true
	d.Emit(stream.Event{Type: stream.TypeFail, Output: "- a\n+ b\n  c\n"})
	Test(t, "formatter: a diff is colored on a terminal", func(t *T) {
		t.Ok(strings.Contains(out.String(), "\033[31m- a\033[0m") && strings.Contains(out.String(), "\033[32m+ b"))
	})

}
