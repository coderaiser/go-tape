package p

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestPanics(t *testing.T) {
	Test(t, "panics: nil pointer", func(t *T) {
		var p *int
		t.Ok(*p)
		t.End()
	})
	Test(t, "panics: next", func(t *T) {
		t.Ok(true)
		t.End()
	})
}
