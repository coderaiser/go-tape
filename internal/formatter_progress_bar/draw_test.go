package formatter_progress_bar

import (
	"testing"

	"github.com/coderaiser/go-tape"
)

func TestDrawLine(t *testing.T) {
	tape.Test(t, "formatter-progress-bar: draw: a long line does not wrap", func(t *tape.T) {
		t.Equal(DrawLine("x"), "\033[?7l\rx\033[K")
		t.End()
	})
}
