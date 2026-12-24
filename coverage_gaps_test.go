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
	quiet.Operator("x", operator.Fail("x"))
	quiet.assert(operator.Fail("x"), nil)

	other := recorded()
	other.ended = true
	other.Operator("x", operator.Fail("x"))

	_, empty := trace(100)

	Test(t, "gaps: branches", func(t *T) {
		t.DeepEqual([]any{empty, indent(empty), errorLine("Error: x")}, []any{"", "", "Error: x"})
	})
}
