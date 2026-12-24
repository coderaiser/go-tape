package p

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestCounting(t *testing.T) {
	Test(t, "counting: two", func(t *T) {
		t.Ok(true)
		t.Ok(true)
		t.End()
	})
	Test(t, "counting: a/b", func(t *T) {
		t.Ok(true)
		t.End()
	})
}
