package loop

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestLoop(t *testing.T) {
	for _, name := range []string{"loop: a", "loop: b", "loop: c"} {
		Test(t, name, func(t *T) {
			t.Ok(true)
		})
	}
	Test(t, `loop: raw`, func(t *T) {
		t.Ok(true)
	})
	Test.Skip(t, "loop: skipped", nil)
	Test(t, "loop: last", func(t *T) {
		t.Ok(true)
	})
}
