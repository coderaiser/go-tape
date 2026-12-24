package tape

import (
	"testing"
)

func TestGapsOptions(t *testing.T) {
	Test(t, "without scope", func(t *T) {
		t.Ok(true)
		t.Ok(true)
	}, Options{CheckScopes: CheckOff, CheckAssertionsCount: CheckOff})

	Test(t, "gaps: a check can be turned on for one test", func(t *T) {
		t.Match(validate("hello", 1, Options{CheckScopes: CheckOn}), "Scope should be defined")
	})
}

func TestGapsOperator(t *testing.T) {
	Test(t, "gaps: a named operator keeps the message of its result", func(t *T) {
		tt := recorded()
		tt.Operator("isThree", BuiltinOperators.Equal(3, 3, "should be three"))
		t.NotOk(tt.TB().Failed())
	})
}
