package stub_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/stub"
)

func TestStub(t *testing.T) {
	first := stub.New(1).WithName("first")
	second := stub.New()
	idle := second.LastArgs()
	returned := first.Call("a")
	second.Call()

	Test(t, "stub: returns the values", func(t *T) {
		t.DeepEqual(returned, []any{1})
	})
	Test(t, "stub: name", func(t *T) {
		t.Equal(first.Name(), "first")
	})
	Test(t, "stub: called once", func(t *T) {
		t.DeepEqual([]any{first.Called(), first.CallCount(), first.LastArgs(), idle == nil}, []any{true, 1, []any{"a"}, true})
	})
	Test(t, "stub: order", func(t *T) {
		t.DeepEqual([]bool{first.CalledBefore(second), second.CalledAfter(first), second.CalledBefore(first)}, []bool{true, true, false})
	})
}
