package tape

import (
	"fmt"

	"github.com/coderaiser/go-tape/internal/operator"
	"github.com/coderaiser/go-tape/stub"
)

const noStubName = "Looks like you forget to define name of a stub, use: stub.New().WithName(\"functionName\")"

func missing(stubs ...*stub.Stub) (Result, bool) {
	for _, s := range stubs {
		if s == nil {
			return operator.Fail("Expected stub, but received: nil"), true
		}
	}
	return Result{}, false
}

func (tt *T) stubAssert(name string, check func() Result, stubs ...*stub.Stub) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	r, bad := missing(stubs...)
	if !bad {
		r = check()
	}
	r.Operator = name
	tt.Report(r)
}

func text(message []string, fallback string) string {
	if len(message) > 0 {
		return message[0]
	}
	return fallback
}

func (tt *T) CalledWith(s *stub.Stub, args []any, message ...string) {
	tt.t.Helper()
	tt.stubAssert("calledWith", func() Result {
		if !s.Called() {
			return operator.Fail("Expected function to be called with arguments, but not called at all")
		}
		r := operator.DeepEqual(s.LastArgs(), append([]any{}, args...))
		r.Message = text(message, "should be called with 'args'")
		return r
	}, s)
}

func (tt *T) CalledWithNoArgs(s *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.stubAssert("calledWithNoArgs", func() Result {
		if !s.Called() {
			return operator.Fail("Expected function to be called with no arguments, but not called at all")
		}
		r := operator.DeepEqual(s.LastArgs(), []any{})
		r.Message = text(message, "should be called with no arguments")
		return r
	}, s)
}

func (tt *T) NotCalled(s *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.stubAssert("notCalled", func() Result {
		r := operator.NotOk(s.Called())
		r.Message = text(message, "should not be called")
		return r
	}, s)
}

func (tt *T) calls(name string, s *stub.Stub, count int, message string) {
	tt.t.Helper()
	tt.stubAssert(name, func() Result {
		r := operator.Equal(s.CallCount(), count)
		r.Message = message
		return r
	}, s)
}

func (tt *T) CalledCount(s *stub.Stub, count int, message ...string) {
	tt.t.Helper()
	tt.calls("calledCount", s, count, text(message, "should be called"))
}

func (tt *T) CalledOnce(s *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.calls("calledOnce", s, 1, text(message, "should be called once"))
}

func (tt *T) CalledTwice(s *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.calls("calledTwice", s, 2, text(message, "should be called twice"))
}

func order(first, second *stub.Stub, word string, is func() bool) Result {
	if first.Name() == "" || second.Name() == "" {
		return operator.Fail(noStubName)
	}
	for _, s := range []*stub.Stub{first, second} {
		if !s.Called() {
			return operator.Fail(fmt.Sprintf("Expected function '%s' to be called %s '%s' but '%s' not called at all", first.Name(), word, second.Name(), s.Name()))
		}
	}
	r := operator.Ok(is())
	r.Message = fmt.Sprintf("should call '%s' %s '%s'", first.Name(), word, second.Name())
	return r
}

func (tt *T) CalledBefore(first, second *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.stubAssert("calledBefore", func() Result {
		r := order(first, second, "before", func() bool { return first.CalledBefore(second) })
		r.Message = text(message, r.Message)
		return r
	}, first, second)
}

func (tt *T) CalledAfter(first, second *stub.Stub, message ...string) {
	tt.t.Helper()
	tt.stubAssert("calledAfter", func() Result {
		r := order(first, second, "after", func() bool { return first.CalledAfter(second) })
		r.Message = text(message, r.Message)
		return r
	}, first, second)
}

func (tt *T) CalledInOrder(stubs []*stub.Stub, message ...string) {
	tt.t.Helper()
	tt.stubAssert("calledInOrder", func() Result {
		for i := 0; i+1 < len(stubs); i++ {
			first, second := stubs[i], stubs[i+1]
			r := order(first, second, "before", func() bool { return first.CalledBefore(second) })
			if !r.Ok {
				return r
			}
		}
		return operator.Pass(text(message, "should call in order"))
	}, stubs...)
}
