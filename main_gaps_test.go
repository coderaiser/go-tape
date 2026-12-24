package tape

import (
	"testing"

	"github.com/coderaiser/go-tape/stub"
)

type exit int

func (e exit) Run() int {
	return int(e)
}

func TestGapsMain(t *testing.T) {
	ran := 0
	CallWhenTestsEnds(func() { ran++ })
	code := Main(exit(2))

	Test(t, "gaps: main runs the callbacks and keeps the code", func(t *T) {
		t.DeepEqual([]any{code, ran}, []any{2, 1})
	})
}

func TestGapsStubMessage(t *testing.T) {
	called := stub.New().WithName("called")
	called.Call(1)

	Test(t, "gaps: a stub assertion with a custom message", func(t *T) {
		t.CalledWith(called, []any{1}, "custom")
	})
}
