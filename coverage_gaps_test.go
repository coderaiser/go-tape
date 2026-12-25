package tape

import (
	"os"
	"testing"

	"github.com/coderaiser/go-tape/internal/operator"
	"github.com/coderaiser/go-tape/stub"
)

func TestGapsBranches(t *testing.T) {
	collect := os.Getenv("TAPE_COLLECT")
	os.Setenv("TAPE_COLLECT", "1")
	only := Test.Only
	only(t, "gaps: collected", nil)
	setOnlyName("")
	os.Setenv("TAPE_COLLECT", collect)

	quiet := recorded()
	quiet.at = "a_test.go:1"
	quiet.emit(operator.Fail("x"), "", "")
	quiet.closed.Store(true)
	quiet.Operator("x", operator.Fail("x"))
	quiet.CalledOnce(stub.New())
	quiet.assert(operator.Fail("x"), nil)

	other := recorded()
	other.ended = true
	other.Operator("x", operator.Fail("x"))
	other.CalledOnce(stub.New())

	never := stub.New().WithName("never")
	done := stub.New().WithName("done")
	done.Call()
	order := recorded()
	order.CalledBefore(done, never)

	_, empty := trace(100)

	Test(t, "gaps: branches", func(t *T) {
		t.DeepEqual([]any{IsOnlyTests(), empty, indent(empty), errorLine("Error: x")}, []any{true, "", "", "Error: x"})
	})
}

func TestNoStack(t *testing.T) {
	Test(t, "coverage: a failure with no stack", func(t *T) {
		tt := recorded()
		tt.emit(Result{}, "a_test.go:1", noStack)
		t.Ok(tt.TB().Failed())
		t.End()
	})
}
