package p

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

type MyT struct{ *T }

var MyTest = Extend(func(base *T) *MyT { return &MyT{T: base} })

func TestOnlyParens(t *testing.T) {
	MyTest.Only(t, "only: run (fast)", func(t *MyT) {
		t.Ok(true)
		t.End()
	})
}

func TestOther(t *testing.T) {
	Test(t, "only: other", func(t *T) {
		t.Ok(false)
		t.End()
	})
	MyTest(t, "only: extended", func(t *MyT) {
		t.Ok(false)
		t.End()
	})
}
