package tape

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coderaiser/go-tape/internal/config"
	"github.com/coderaiser/go-tape/internal/operator"
	"github.com/coderaiser/go-tape/internal/scope"
)

var (
	mu       sync.Mutex
	onlyName string

	// reportSkips controls whether Skip paths emit --- SKIP events into the
	// go test stream (which the runner counts as `# skip N`). It is disabled
	// by go-tape's own machinery tests so the suite's permanent self-tests
	// do not pollute every dev run with phantom skips — mirroring supertape,
	// whose .skip/.only specs run in an isolated harness.
	reportSkips = true
)

func setOnlyName(name string) {
	mu.Lock()
	onlyName = name
	mu.Unlock()
}

func isExcluded(name string) bool {
	if names := os.Getenv("TAPE_ONLY"); names != "" {
		return !slices.Contains(strings.Split(names, "\n"), name)
	}
	mu.Lock()
	defer mu.Unlock()
	return onlyName != "" && name != onlyName
}

func validate(name string, assertions int, options ...Options) string {
	option := merge(options)
	if option.CheckScopes.enabled(config.CheckScopes()) && !scope.Valid(name) {
		return fmt.Sprintf("Scope should be defined before first colon: 'scope: subject', received: '%s'", name)
	}
	if !option.CheckAssertionsCount.enabled(config.CheckAssertionsCount()) || assertions == 1 {
		return ""
	}
	if assertions > 1 {
		return "Only one assertion per test allowed, looks like you have more"
	}
	return "Only one assertion per test allowed, looks like you have none"
}

// TestFn is a callable type for running subtests.
// Being a named type allows .Skip() and .Only() methods to be attached,
// enabling Test.Skip(t, name, fn) and Test.Only(t, name, fn) syntax.
type TestFn func(t *testing.T, name string, fn func(t *T), options ...Options)

// Skip marks the subtest as skipped without running its body.
// Use as Test.Skip(t, name, fn).
//
// Mirrors supertape's test.skip: the body never runs, but the test is
// reported in the summary as `# skip N`. Implemented by registering a
// skipping subtest so a --- SKIP event reaches the runner; the parent
// test is not affected.
func (f TestFn) Skip(t *testing.T, name string, _ func(t *T), _ ...Options) {
	t.Helper()
	skipTest(t, name)
}

// Only runs a single subtest, skipping all others.
// Use as Test.Only(t, name, fn).
func (f TestFn) Only(t *testing.T, name string, fn func(t *T), options ...Options) {
	t.Helper()
	markOnly(t, name)
	setOnlyName(name)
	t.Cleanup(func() { setOnlyName("") })
	f(t, name, fn, options...)
}

func skipTest(t *testing.T, name string) {
	t.Helper()
	skippedTests.Add(1)
	if collecting() {
		t.Log("TAPE_COLLECTED:")
		return
	}
	if !reportSkips {
		return
	}
	t.Run(name, func(t *testing.T) { t.Skip() })
}

func markOnly(t *testing.T, name string) {
	t.Helper()
	onlyTests.Store(true)
	if collecting() {
		t.Log("TAPE_ONLY_NAME:" + encode(name))
	}
}

func collecting() bool {
	return os.Getenv("TAPE_COLLECT") == "1"
}

func encode(value any) string {
	b, _ := json.Marshal(value)
	return string(b)
}

var Test TestFn = func(t *testing.T, name string, fn func(t *T), options ...Options) {
	t.Helper()

	if collecting() {
		t.Log("TAPE_COLLECTED:")
		return
	}

	if isExcluded(name) {
		skipTest(t, name)
		return
	}

	skip, last := stopState()
	if skip {
		return
	}

	option := merge(options)
	at, _ := trace(0)

	t.Run(name, func(t *testing.T) {
		t.Helper()

		if counting() {
			t.Log("TAPE_BLOCK:")
			t.Log("TAPE_NAME:" + encode(struct {
				Name      string `json:"name"`
				At        string `json:"at"`
				Duplicate bool   `json:"duplicate"`
			}{name, at, option.CheckDuplicates.enabled(config.CheckDuplicates())}))
		}
		if last {
			t.Log("TAPE_LAST:")
		}

		tt := newT(t)
		tt.at = at
		done := make(chan struct{})
		var crash, crashAt, stack string

		go func() {
			defer close(done)
			defer func() {
				if r := recover(); r != nil {
					crash = fmt.Sprint(r)
					crashAt, stack = trace(0)
				}
			}()
			fn(tt)
		}()

		timeout := option.Timeout
		if timeout == 0 {
			timeout = config.Timeout()
		}

		select {
		case <-done:
		case <-time.After(timeout):
			tt.closed.Store(true)
			result := operator.Fail("timeout")
			result.At = at
			tt.emit(result, at, "")
			return
		}

		if crash != "" {
			result := operator.Fail("Error: " + crash)
			tt.emit(result, crashAt, stack)
			return
		}

		if config.CheckEnd() && !tt.ended {
			result := operator.Fail("t.end() not called")
			result.At = at
			tt.Report(result)
			return
		}

		if message := validate(name, tt.assertions, option); message != "" {
			result := operator.Fail(message)
			result.At = at
			tt.Report(result)
		}
	})
}
