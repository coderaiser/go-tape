package tape

import (
	"os"
	"testing"
)

func recorded() *T {
	return newT(&testing.T{})
}

func TestParityEndTwice(t *testing.T) {
	Test(t, "parity: a second end fails", func(t *T) {
		tt := recorded()
		tt.End()
		tt.End()
		t.Ok(tt.TB().Failed())
		t.End()
	})
}

func TestParityAssertAfterEnd(t *testing.T) {
	Test(t, "parity: an assertion after end fails", func(t *T) {
		tt := recorded()
		tt.End()
		tt.Ok(true)
		t.Ok(tt.TB().Failed())
		t.End()
	})
}

func TestParityClosed(t *testing.T) {
	Test(t, "parity: a timed out test ignores assertions", func(t *T) {
		tt := recorded()
		tt.closed.Store(true)
		tt.Ok(false)
		tt.Report(Result{})
		t.NotOk(tt.TB().Failed())
		t.End()
	})
}

func TestParityValidateNone(t *testing.T) {
	Test(t, "parity: no assertion is invalid", func(t *T) {
		t.Match(validate("a: b", 0), "have none")
		t.End()
	})
}

func TestParityValidateMore(t *testing.T) {
	Test(t, "parity: two assertions are invalid", func(t *T) {
		t.Match(validate("a: b", 2), "have more")
		t.End()
	})
}

func TestParityValidateScope(t *testing.T) {
	Test(t, "parity: a name without scope is invalid", func(t *T) {
		t.Match(validate("hello", 1), "Scope should be defined")
		t.End()
	})
}

func TestParityOnlyFromEnv(t *testing.T) {
	Test(t, "parity: TAPE_ONLY excludes other names", func(t *T) {
		previous := os.Getenv("TAPE_ONLY")
		os.Setenv("TAPE_ONLY", "a: b")
		excluded := isExcluded("a: c")
		os.Setenv("TAPE_ONLY", previous)
		t.Ok(excluded)
		t.End()
	})
}

func TestParityPrintable(t *testing.T) {
	Test(t, "parity: a value that JSON cannot hold is printed", func(t *T) {
		t.Equal(printable(func() {}) != nil, true)
		t.End()
	})
}

func TestParityOperatorsAfterEnd(t *testing.T) {
	Test(t, "parity: every operator fails after end", func(t *T) {
		tt := recorded()
		tt.End()
		tt.ReportCustom(true, "custom", "", 1, 1)
		tt.Equal(1, 1)
		tt.NotEqual(1, 2)
		tt.DeepEqual(1, 1)
		tt.NotDeepEqual(1, 2)
		tt.Ok(true)
		tt.NotOk(false)
		tt.Match("a", "a")
		tt.NotMatch("a", "b")
		tt.Pass()
		tt.Fail("x")
		t.Equal(tt.assertions, 11)
		t.End()
	})
}

func TestParityMisuse(t *testing.T) {
	Test(t, "parity: an assertion after end uses the operator", func(t *T) {
		tt := recorded()
		tt.End()
		tt.Ok(true)
		t.Match(operatorAt(), "Object")
		t.End()
	})
	Test(t, "parity: a timed out test ignores a second end", func(t *T) {
		tt := recorded()
		tt.End()
		tt.closed.Store(true)
		tt.End()
		t.NotOk(tt.TB().Failed())
		t.End()
	})
}

type pointerHelper struct{}

type genericHelper[V any] struct{}

func TestParityHelperPrefixes(t *testing.T) {
	Test(t, "parity: a generic helper pointer has prefixes", func(t *T) {
		t.Match(helperPrefixes(&genericHelper[int]{})[0], `genericHelper\[\.\.\.\]\.$`)
		t.End()
	})
	Test(t, "parity: a helper pointer uses its type", func(t *T) {
		t.Match(helperPrefixes(&pointerHelper{})[1], `\(\*pointerHelper\)\.$`)
		t.End()
	})
	Test(t, "parity: a helper with no type has no prefix", func(t *T) {
		t.Equal(len(helperPrefixes(nil)), 0)
		t.End()
	})
}

type checked struct{ *T }

func (c checked) IsOne(value int) {
	c.Equal(value, 1)
}

func TestParityHelperCall(t *testing.T) {
	check := Extend(func(t *T) checked { return checked{t} })

	check(t, "parity: a helper assertion passes", func(t checked) {
		t.IsOne(1)
		t.End()
	})
}
