package formatter_fail_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/formatter_fail"
	"github.com/coderaiser/go-tape/internal/stream"
)

func TestGaps(t *testing.T) {
	result := formatter_fail.New().Event(stream.Event{Type: stream.TypeTest, Test: "a: b"})

	Test(t, "formatter-fail: a test start is silent", func(t *T) {
		t.Equal(result, "")
	})
}
