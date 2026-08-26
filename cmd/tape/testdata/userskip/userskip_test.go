package userskip_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

// TestSkip users the public Test.Skip API; the runner must report
// `# skip 1` for it. The skipped body would fail the whole run if it
// ever executed.
func TestUserSkip(t *testing.T) {
	Test(t, "userskip: ran", func(t *T) {
		t.Ok(true)
		t.End()
	})
	Test.Skip(t, "userskip: skipped via Test.Skip", func(t *T) {
		t.Ok(false)
		t.End()
	})
}
