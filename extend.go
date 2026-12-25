package tape

import (
	"testing"

	"github.com/coderaiser/go-tape/internal/operator"
)

// Operators contains the built-in assertion functions for extension packages.
// Extensions should use these functions (Equal, NotEqual, DeepEqual, etc.) to
// build named operators, then read the Result.Output field for the diff string.
// This mirrors the supertape extension API: operators are the building block,
// and the diff is encapsulated inside the Result.
type Operators struct {
	Equal        func(result, expected any, message ...string) Result
	NotEqual     func(result, expected any, message ...string) Result
	DeepEqual    func(result, expected any, message ...string) Result
	NotDeepEqual func(result, expected any, message ...string) Result
	Ok           func(result any, message ...string) Result
	NotOk        func(result any, message ...string) Result
	Match        func(result string, pattern any, message ...string) Result
	NotMatch     func(result string, pattern any, message ...string) Result
	Pass         func(message string) Result
	Fail         func(message string) Result
}

// BuiltinOperators is the canonical instance passed to extension factories.
var BuiltinOperators = Operators{
	Equal: func(result, expected any, message ...string) Result {
		return named(operator.Equal(result, expected), message)
	},
	NotEqual: func(result, expected any, message ...string) Result {
		return named(operator.NotEqual(result, expected), message)
	},
	DeepEqual: func(result, expected any, message ...string) Result {
		return named(operator.DeepEqual(result, expected), message)
	},
	NotDeepEqual: func(result, expected any, message ...string) Result {
		return named(operator.NotDeepEqual(result, expected), message)
	},
	Ok:    func(result any, message ...string) Result { return named(operator.Ok(result), message) },
	NotOk: func(result any, message ...string) Result { return named(operator.NotOk(result), message) },
	Match: func(result string, pattern any, message ...string) Result {
		return named(operator.Match(result, pattern), message)
	},
	NotMatch: func(result string, pattern any, message ...string) Result {
		return named(operator.NotMatch(result, pattern), message)
	},
	Pass: operator.Pass,
	Fail: operator.Fail,
}

// ExtendFn[XT] is the return type of Extend. Being a named type allows
// .Skip() and .Only() to be attached, mirroring TestFn for extended T.
type ExtendFn[XT any] func(t *testing.T, name string, fn func(XT), options ...Options)

// Skip marks the subtest as skipped without running its body.
// Mirrors supertape's extendedTape.skip: registers a skipping subtest so
// the run reports `# skip N`.
func (f ExtendFn[XT]) Skip(t *testing.T, name string, _ func(XT), _ ...Options) {
	t.Helper()
	skipTest(t, name)
}

// Only runs one subtest; all others are skipped via the onlyName guard.
func (f ExtendFn[XT]) Only(t *testing.T, name string, fn func(XT), options ...Options) {
	t.Helper()
	markOnly(t, name)
	setOnlyName(name)
	t.Cleanup(func() { setOnlyName("") })
	f(t, name, fn, options...)
}

// Extend creates a test function that passes an extended T to fn.
func Extend[XT any](factory func(*T) XT) ExtendFn[XT] {
	return ExtendFn[XT](func(t *testing.T, name string, fn func(XT), options ...Options) {
		t.Helper()
		Test(t, name, func(base *T) {
			extended := factory(base)
			base.helpers = helperPrefixes(extended)
			fn(extended)
		}, options...)
	})
}
