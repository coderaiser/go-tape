package tape

import (
	"fmt"
	"os"
	"runtime/debug"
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

func validate(name string, assertions int) string {
	if config.CheckScopes() && !scope.Valid(name) {
		return fmt.Sprintf("Scope should be defined before first colon: 'scope: subject', received: '%s'", name)
	}
	if !config.CheckAssertionsCount() || assertions == 1 {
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
type TestFn func(t *testing.T, name string, fn func(t *T))

// Skip marks the subtest as skipped without running its body.
// Use as Test.Skip(t, name, fn).
//
// Mirrors supertape's test.skip: the body never runs, but the test is
// reported in the summary as `# skip N`. Implemented by registering a
// skipping subtest so a --- SKIP event reaches the runner; the parent
// test is not affected.
func (f TestFn) Skip(t *testing.T, name string, _ func(t *T)) {
	t.Helper()
	if !reportSkips {
		return
	}
	t.Run(name, func(t *testing.T) { t.Skip() })
}

// Only runs a single subtest, skipping all others.
// Use as Test.Only(t, name, fn).
func (f TestFn) Only(t *testing.T, name string, fn func(t *T)) {
	t.Helper()
	setOnlyName(name)
	t.Cleanup(func() { setOnlyName("") })
	f(t, name, fn)
}

var Test TestFn = func(t *testing.T, name string, fn func(t *T)) {
	t.Helper()

	if isExcluded(name) {
		if reportSkips {
			t.Run(name, func(t *testing.T) { t.Skip() })
		}
		return
	}

	skip, last := stopState()
	if skip {
		return
	}

	t.Run(name, func(t *testing.T) {
		t.Helper()

		if counting() {
			t.Log("TAPE_BLOCK:")
		}
		if last {
			t.Log("TAPE_LAST:")
		}

		tt := newT(t)
		done := make(chan struct{})
		var crash, stack string

		go func() {
			defer close(done)
			defer func() {
				if r := recover(); r != nil {
					crash, stack = fmt.Sprint(r), string(debug.Stack())
				}
			}()
			fn(tt)
		}()

		select {
		case <-done:
		case <-time.After(config.Timeout()):
			tt.closed.Store(true)
			t.Fatalf("tape: test timed out after %s", config.Timeout())
		}

		if crash != "" {
			result := operator.Fail(crash)
			result.Output = crash + "\n" + stack
			tt.Report(result)
			return
		}

		if config.CheckEnd() && !tt.ended {
			t.Fatal("tape: t.End() not called")
		}

		if message := validate(name, tt.assertions); message != "" {
			tt.Report(operator.Fail(message))
		}
	})
}
