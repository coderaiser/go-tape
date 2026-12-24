package formatter_time_test

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter_time"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestGaps(t *testing.T) {
	t.Setenv("TAPE_TIME", "0")
	out := &strings.Builder{}
	hidden := formatter_time.New(10, out)
	hidden.Event(stream.Event{Type: stream.TypeTestEnd})
	end := hidden.End(1, 0, 0)

	Test(t, "formatter-time: TAPE_TIME=0 draws nothing", func(t *T) {
		t.Equal(out.String(), "")
	})
	Test(t, "formatter-time: summary without a bar", func(t *T) {
		t.Match(end, "# tests 1")
	})
}
