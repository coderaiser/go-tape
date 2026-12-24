package tape

import (
	"os"
	"testing"

	"github.com/coderaiser/go-tape/stub"
)

func TestGapsStubs(t *testing.T) {
	first := stub.New("result").WithName("first")
	second := stub.New().WithName("second")
	first.Call()
	second.Call(1)

	Test(t, "gaps: calledWith", func(t *T) {
		t.CalledWith(second, []any{1})
	})
	Test(t, "gaps: calledWithNoArgs", func(t *T) {
		t.CalledWithNoArgs(first)
	})
	Test(t, "gaps: notCalled", func(t *T) {
		t.NotCalled(stub.New())
	})
	Test(t, "gaps: calledOnce", func(t *T) {
		t.CalledOnce(first)
	})
	Test(t, "gaps: calledCount", func(t *T) {
		t.CalledCount(second, 1)
	})
	Test(t, "gaps: calledBefore", func(t *T) {
		t.CalledBefore(first, second)
	})
	Test(t, "gaps: calledAfter", func(t *T) {
		t.CalledAfter(second, first)
	})
	Test(t, "gaps: calledInOrder", func(t *T) {
		t.CalledInOrder([]*stub.Stub{first, second})
	})
	Test(t, "gaps: stub operators fail", func(t *T) {
		tt := recorded()
		tt.CalledTwice(first)
		tt.CalledWith(nil, nil)
		tt.CalledBefore(second, first)
		tt.CalledAfter(stub.New(), first)
		tt.CalledInOrder([]*stub.Stub{second, first})
		tt.CalledWith(stub.New(), nil)
		tt.CalledWithNoArgs(stub.New())
		t.Ok(tt.TB().Failed())
	})
}

func TestGapsOptions(t *testing.T) {
	Test(t, "without scope", func(t *T) {
		t.Ok(true)
		t.Ok(true)
	}, Options{CheckScopes: CheckOff, CheckAssertionsCount: CheckOff})

	Test(t, "gaps: a check can be turned on for one test", func(t *T) {
		t.Match(validate("hello", 1, Options{CheckScopes: CheckOn}), "Scope should be defined")
	})
}

func TestGapsOperator(t *testing.T) {
	Test(t, "gaps: a named operator keeps the message of its result", func(t *T) {
		tt := recorded()
		tt.Operator("isThree", BuiltinOperators.Equal(3, 3, "should be three"))
		t.NotOk(tt.TB().Failed())
	})
}

func TestGapsState(t *testing.T) {
	ended := false
	before := len(ends)
	CallWhenTestsEnds(func() { ended = true })
	registered := len(ends) - before

	recorded().Ok(false)
	reportSkips = false
	Test.Skip(t, "gaps: skipped", nil)
	reportSkips = true

	Test(t, "gaps: run state", func(t *T) {
		t.DeepEqual([]any{registered, ended, IsFailTests(), IsSkipTests()}, []any{1, false, true, true})
	})
}

func TestMain(m *testing.M) {
	CallWhenTestsEnds(func() {})
	os.Exit(Main(m))
}
