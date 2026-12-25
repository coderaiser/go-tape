package misuse

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestMisuse(t *testing.T) {
	Test(t, "misuse: after end", func(t *T) {
		t.End()
		t.Ok(true)
	})
	Test(t, "misuse: end twice", func(t *T) {
		t.Ok(true)
		t.End()
		t.End()
	})
}
