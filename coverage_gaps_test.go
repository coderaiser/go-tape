package tape

import (
	"testing"

	"github.com/coderaiser/go-tape/internal/operator"
)

func TestGapsBranches(t *testing.T) {
	quiet := recorded()
	quiet.at = "a_test.go:1"
	quiet.emit(operator.Fail("x"), "", "")
	quiet.closed.Store(true)
	quiet.Equal(1, 2)

	other := recorded()
	other.ended = true
	other.Ok(true)

	_, empty := trace(100)

	Test(t, "gaps: branches", func(t *T) {
		t.DeepEqual([]any{empty, indent(empty), errorLine("Error: x")}, []any{"", "", "Error: x"})
	})
}
