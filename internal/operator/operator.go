package operator

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"unsafe"

	"github.com/coderaiser/go-tape/internal/diff"
)

// Result mirrors supertape's testState object exactly.
type Result struct {
	Ok       bool
	Message  string // "should equal", "should be truthy", etc.
	Operator string // operator name e.g. "equal", "ok", "match"
	Result   any    // actual value
	Expected any    // expected value
	Output   string // diff or detail — empty on pass
	At       string // source location (filled by T.Report, not operator)
}

func Equal(result, expected any) Result {
	ok := same(result, expected)
	out := ""
	if !ok {
		out = diff.Diff(expected, result)
		if out == "" {
			out = "values not equal, but deepEqual"
		}
	}
	return Result{Ok: ok, Message: "should equal", Operator: "equal", Result: result, Expected: expected, Output: out}
}

func same(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if x.Type() != y.Type() {
		return false
	}
	switch x.Kind() {
	case reflect.Float32, reflect.Float64:
		return sameFloat(x.Float(), y.Float())
	case reflect.Slice:
		return x.IsNil() && y.IsNil() || x.Cap() > 0 && x.Pointer() == y.Pointer() && x.Len() == y.Len()
	case reflect.Map:
		return x.Pointer() == y.Pointer()
	case reflect.Struct, reflect.Array:
		return false
	case reflect.Func:
		return (*[2]uintptr)(unsafe.Pointer(&a))[1] == (*[2]uintptr)(unsafe.Pointer(&b))[1]
	}
	return a == b
}

func sameFloat(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return math.IsNaN(a) && math.IsNaN(b)
	}
	return a == b && math.Signbit(a) == math.Signbit(b)
}

func NotEqual(result, expected any) Result {
	ok := !same(result, expected)
	out := ""
	if !ok {
		out = "values are the same"
	}
	return Result{Ok: ok, Message: "should not equal", Operator: "notEqual", Result: result, Expected: expected, Output: out}
}

// DeepEqual asserts deep equality.
func DeepEqual(result, expected any) Result {
	ok := reflect.DeepEqual(result, expected) || bothNaN(result, expected)
	out := ""
	if !ok {
		out = diff.Diff(expected, result)
	}
	return Result{Ok: ok, Message: "should deep equal", Operator: "deepEqual", Result: result, Expected: expected, Output: out}
}

// NotDeepEqual asserts values are not deeply equal.
func NotDeepEqual(result, expected any) Result {
	ok := !reflect.DeepEqual(result, expected) && !bothNaN(result, expected)
	out := ""
	if !ok {
		out = diff.Diff(expected, result)
	}
	return Result{Ok: ok, Message: "should not deep equal", Operator: "notDeepEqual", Result: result, Expected: expected, Output: out}
}

// Ok asserts result is truthy.
func Ok(result any) Result {
	ok := truthy(result)
	out := ""
	if !ok {
		out = diff.Diff("truthy", result)
	}
	return Result{Ok: ok, Message: "should be truthy", Operator: "ok", Result: result, Expected: "truthy", Output: out}
}

// NotOk asserts result is falsy.
func NotOk(result any) Result {
	ok := !truthy(result)
	out := ""
	if !ok {
		out = diff.Diff("falsy", result)
	}
	return Result{Ok: ok, Message: "should be falsy", Operator: "notOk", Result: result, Expected: "falsy", Output: out}
}

// Match asserts result matches pattern.
// pattern may be a string or *regexp.Regexp.
func Match(result string, pattern any) Result {
	re, err := toRegexp(pattern)
	if err != nil {
		return Result{Ok: false, Message: "should match", Operator: "match", Result: result, Expected: pattern, Output: err.Error()}
	}
	ok := re.MatchString(result)
	out := ""
	if !ok {
		out = diff.Diff(pattern, result)
	}
	return Result{Ok: ok, Message: "should match", Operator: "match", Result: result, Expected: pattern, Output: out}
}

// NotMatch asserts result does not match pattern.
// pattern may be a string or *regexp.Regexp.
func NotMatch(result string, pattern any) Result {
	re, err := toRegexp(pattern)
	if err != nil {
		return Result{Ok: false, Message: "should not match", Operator: "notMatch", Result: result, Expected: pattern, Output: err.Error()}
	}
	ok := !re.MatchString(result)
	out := ""
	if !ok {
		out = diff.Diff(pattern, result)
	}
	return Result{Ok: ok, Message: "should not match", Operator: "notMatch", Result: result, Expected: pattern, Output: out}
}

// Pass generates a passing result.
func Pass(message string) Result {
	return Result{Ok: true, Message: "pass", Operator: "pass", Result: message}
}

// Fail generates a failing result.
func Fail(message string) Result {
	return Result{Ok: false, Message: "fail", Operator: "fail", Result: message, Output: message}
}

func bothNaN(a, b any) bool {
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if !x.IsValid() || !y.IsValid() || x.Type() != y.Type() || !x.CanFloat() {
		return false
	}
	return math.IsNaN(x.Float()) && math.IsNaN(y.Float())
}

// truthy checks if v is truthy.
func truthy(v any) bool {
	if v == nil {
		return false
	}
	val := reflect.ValueOf(v)
	switch val.Kind() {
	case reflect.Float32, reflect.Float64:
		return val.Float() != 0 && !math.IsNaN(val.Float())
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr, reflect.Complex64, reflect.Complex128:
		return !val.IsZero()
	case reflect.Slice, reflect.Map, reflect.Chan,
		reflect.Func, reflect.Pointer, reflect.UnsafePointer:
		return !val.IsNil()
	}
	return true
}

var escape = regexp.MustCompile(`(^|[^\\])([\^()\[])`)

func encode(pattern string) string {
	return escape.ReplaceAllString(escape.ReplaceAllString(pattern, `$1\$2`), `$1\$2`)
}

// toRegexp converts a string or *regexp.Regexp to *regexp.Regexp.
func toRegexp(pattern any) (*regexp.Regexp, error) {
	switch p := pattern.(type) {
	case *regexp.Regexp:
		return p, nil
	case string:
		if p == "" {
			return nil, fmt.Errorf("regexp cannot be empty")
		}
		return regexp.Compile(encode(p))
	default:
		return nil, fmt.Errorf("unsupported pattern type %T", pattern)
	}
}
