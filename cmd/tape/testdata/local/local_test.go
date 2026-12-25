package local

import (
	"testing"

	. "github.com/coderaiser/go-tape"
)

type extended struct {
	*T
}

func (t extended) IsOne(value int) {
	t.Equal(value, 1, "should be one")
}

func TestLocal(t *testing.T) {
	test := Extend(func(t *T) extended {
		return extended{t}
	})
	test(t, "local: extend", func(t extended) {
		t.IsOne(2)
		t.End()
	})
}
