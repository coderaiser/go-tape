package sub

import (
	"fmt"
	"testing"
	"time"

	. "github.com/coderaiser/go-tape"
)

func TestLoop(t *testing.T) {
	for _, name := range []string{"loop: a", "loop: b", "loop: b"} {
		Test(t, name, func(t *T) {
			t.Comment("hello")
			fmt.Println("printed by the test")
			t.Ok(true)
		})
	}
}

func TestPlain(t *testing.T) {
	t.Error("plain failure")
}

func TestFailures(t *testing.T) {
	Test(t, "gaps: equal", func(t *T) {
		t.Equal(1, 2, "my message")
	})
	Test(t, "gaps: panic", func(t *T) {
		panic("boom")
	})
	Test(t, "gaps: slow", func(t *T) {
		select {}
	}, Options{Timeout: time.Millisecond})
}
