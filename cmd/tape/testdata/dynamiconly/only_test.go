package dynamiconly

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestOnly(t *testing.T) {
	Test(t, "only: before", func(t *T) {
		t.Ok(false)
	})
	name := "only: this"
	Test.Only(t, name, func(t *T) {
		t.Ok(true)
	})
}
