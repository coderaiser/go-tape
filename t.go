package tape

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/coderaiser/go-tape/internal/operator"
)

const noStack = "-"

// T wraps *testing.T with supertape-compatible assertions.
type T struct {
	t          *testing.T
	ended      bool
	assertions int
	closed     atomic.Bool
	at         string
	helpers    []string
}

func newT(t *testing.T) *T { return &T{t: t} }

// TB returns the underlying *testing.T for use with helpers
// that require it directly (e.g. t.TB().TempDir(), t.TB().Fatal(...)).
func (tt *T) TB() *testing.T {
	return tt.t
}

// Setenv sets an environment variable for the duration of the test.
// It is automatically restored when the test ends.
func (tt *T) Setenv(key, value string) {
	tt.t.Helper()
	tt.t.Setenv(key, value)
}

// Report records a Result, marking pass or fail on the underlying test.
func (tt *T) Report(r Result) {
	tt.t.Helper()
	if tt.closed.Load() {
		return
	}
	at, stack := r.At, ""
	if !r.Ok && at == "" {
		at, stack = trace(0, tt.helpers...)
	}
	tt.emit(r, at, stack)
}

func (tt *T) misuse(message string) {
	tt.t.Helper()
	if tt.closed.Load() {
		return
	}
	_, stack := trace(0, tt.helpers...)
	tt.emit(operator.Fail(message), operatorAt(), stack)
}

func (tt *T) emit(r Result, at, stack string) {
	tt.t.Helper()
	if r.Ok {
		if counting() {
			tt.sentinel("TAPE_OK:", struct {
				Message string `json:"message"`
			}{r.Message})
		}
		return
	}
	failedTests.Add(1)
	if at == "" {
		at = tt.at
	}
	switch {
	case stack == noStack:
		stack = ""
	case stack == "" && at != "":
		stack = "at " + at
	}
	tt.sentinel("TAPE:", struct {
		Message  string `json:"message"`
		Operator string `json:"operator"`
		Result   any    `json:"result"`
		Expected any    `json:"expected"`
		Output   string `json:"output"`
		At       string `json:"at"`
		Stack    string `json:"stack"`
	}{r.Message, r.Operator, printable(r.Result), printable(r.Expected), r.Output, at, errorLine(r.Message) + "\n" + indent(stack)})
	tt.t.Fail()
}

func (tt *T) sentinel(prefix string, payload any) {
	tt.t.Helper()
	b, _ := json.Marshal(payload)
	tt.t.Log(prefix + string(b))
}

func counting() bool {
	return os.Getenv("TAPE_COUNT") == "1"
}

func printable(value any) any {
	if _, err := json.Marshal(value); err != nil {
		return fmt.Sprint(value)
	}
	return value
}

func (tt *T) hit() bool {
	tt.t.Helper()
	if tt.closed.Load() {
		return false
	}
	tt.assertions++
	if !tt.ended {
		return true
	}
	tt.misuse("Cannot run assertions after 't.end()' called")
	return false
}

func (tt *T) assert(r Result, message []string) {
	tt.t.Helper()
	if name := calledHelper(tt.helpers); name != "" {
		r.Operator = name
	}
	tt.Report(named(r, message))
}

func named(r Result, message []string) Result {
	if len(message) > 0 {
		r.Message = message[0]
	}
	return r
}

func (tt *T) Operator(name string, r Result) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	r.Operator = name
	tt.Report(r)
}

// ReportCustom records a custom operator result and counts it against the
// one-assertion-per-block guard. Extension packages use it to report named
// operators such as transform, noTransform, report and noReport.
func (tt *T) ReportCustom(ok bool, operatorName, output string, got, expected any) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.Report(Result{
		Ok:       ok,
		Message:  operatorName,
		Operator: operatorName,
		Result:   got,
		Expected: expected,
		Output:   output,
	})
}

// Equal asserts result == expected using strict equality.
// For primitives and pointers only.
// Use DeepEqual for structs, slices, and maps.
func (tt *T) Equal(result, expected any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.Equal(result, expected), message)
}

// NotEqual asserts result != expected.
// For primitives and pointers only.
func (tt *T) NotEqual(result, expected any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.NotEqual(result, expected), message)
}

// DeepEqual asserts deep equality using reflect.DeepEqual.
// Use for structs, slices, and maps.
func (tt *T) DeepEqual(result, expected any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.DeepEqual(result, expected), message)
}

// NotDeepEqual asserts values are not deeply equal.
func (tt *T) NotDeepEqual(result, expected any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.NotDeepEqual(result, expected), message)
}

// Ok asserts result is truthy.
func (tt *T) Ok(result any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.Ok(result), message)
}

// NotOk asserts result is falsy.
func (tt *T) NotOk(result any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.NotOk(result), message)
}

// Match asserts result matches pattern.
// pattern may be a string or *regexp.Regexp.
func (tt *T) Match(result string, pattern any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.Match(result, pattern), message)
}

// NotMatch asserts result does not match pattern.
// pattern may be a string or *regexp.Regexp.
func (tt *T) NotMatch(result string, pattern any, message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	tt.assert(operator.NotMatch(result, pattern), message)
}

// Pass generates an unconditional passing assertion.
func (tt *T) Pass(message ...string) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	msg := "(unnamed assert)"
	if len(message) > 0 {
		msg = message[0]
	}
	tt.Report(operator.Pass(msg))
}

// Fail generates an unconditional failing assertion.
// message may be a string or error.
func (tt *T) Fail(message any) {
	tt.t.Helper()
	if !tt.hit() {
		return
	}
	switch msg := message.(type) {
	case string:
		tt.Report(operator.Fail(msg))
	case error:
		tt.Report(operator.Fail(msg.Error()))
	default:
		tt.Report(operator.Fail("fail"))
	}
}

// Comment prints a TAP comment without counting as an assertion.
func (tt *T) Comment(message string) {
	tt.t.Helper()
	for line := range strings.SplitSeq(strings.TrimSpace(message), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#"))
		tt.sentinel("TAPE_COMMENT:", struct {
			Message string `json:"message"`
		}{line})
	}
}

// End marks the test as intentionally complete.
// Required when TAPE_CHECK_END is enabled (default: on).
func (tt *T) End() {
	tt.t.Helper()
	if tt.ended {
		tt.misuse("Cannot use a couple 't.end()' operators in one test")
		return
	}
	tt.ended = true
}
