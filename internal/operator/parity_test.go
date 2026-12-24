package operator_test

import (
	"math"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/internal/operator"
)

func TestParityOperators(t *testing.T) {
	list := []int{1}
	table := map[int]int{}
	fn := func() {}

	Test(t, "operator: equal: NaN is NaN", func(t *T) {
		t.Ok(operator.Equal(math.NaN(), math.NaN()).Ok)
		t.End()
	})
	Test(t, "operator: equal: zero is not negative zero", func(t *T) {
		t.NotOk(operator.Equal(0.0, math.Copysign(0, -1)).Ok)
		t.End()
	})
	Test(t, "operator: equal: same slice", func(t *T) {
		t.Ok(operator.Equal(list, list).Ok)
		t.End()
	})
	Test(t, "operator: equal: same map", func(t *T) {
		t.Ok(operator.Equal(table, table).Ok)
		t.End()
	})
	Test(t, "operator: equal: same func", func(t *T) {
		t.Ok(operator.Equal(fn, fn).Ok)
		t.End()
	})
	Test(t, "operator: equal: structs with the same fields", func(t *T) {
		t.NotOk(operator.Equal(struct{ A int }{1}, struct{ A int }{1}).Ok)
		t.End()
	})
	Test(t, "operator: equal: arrays with the same items", func(t *T) {
		t.NotOk(operator.Equal([1]int{1}, [1]int{1}).Ok)
		t.End()
	})
	Test(t, "operator: equal: different types", func(t *T) {
		t.NotOk(operator.Equal(1, int64(1)).Ok)
		t.End()
	})
	Test(t, "operator: notEqual: same slice", func(t *T) {
		t.NotOk(operator.NotEqual(list, list).Ok)
		t.End()
	})
	Test(t, "operator: deepEqual: NaN", func(t *T) {
		t.Ok(operator.DeepEqual(math.NaN(), math.NaN()).Ok)
		t.End()
	})
	Test(t, "operator: ok: float zero", func(t *T) {
		t.NotOk(operator.Ok(0.0).Ok)
		t.End()
	})
	Test(t, "operator: ok: int64 zero", func(t *T) {
		t.NotOk(operator.Ok(int64(0)).Ok)
		t.End()
	})
	Test(t, "operator: match: string is a regexp", func(t *T) {
		t.Ok(operator.Match("hello 123", `hello \d+`).Ok)
		t.End()
	})
	Test(t, "operator: match: parens are literal", func(t *T) {
		t.Ok(operator.Match("a (b)", "a (b)").Ok)
		t.End()
	})
	Test(t, "operator: match: empty pattern", func(t *T) {
		t.NotOk(operator.Match("a", "").Ok)
		t.End()
	})
}
