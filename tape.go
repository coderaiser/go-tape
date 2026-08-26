package tape

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/coderaiser/go-tape/internal/config"
	"github.com/coderaiser/go-tape/internal/scope"
)

var (
	mu       sync.Mutex
	count    = make(map[*testing.T]int)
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

// assertOne resets the assertion counter for a test and removes it on cleanup.
func assertOne(t *testing.T) {
	t.Helper()
	mu.Lock()
	count[t] = 0
	mu.Unlock()
	// cleanup prevents memory leak — removes entry after test finishes
	t.Cleanup(func() {
		mu.Lock()
		delete(count, t)
		mu.Unlock()
	})
}

// hit increments the assertion counter and fails if it exceeds one.
func hit(t *testing.T) {
	t.Helper()
	mu.Lock()
	count[t]++
	c := count[t]
	mu.Unlock()
	if c <= 1 {
		return
	}
	if !config.CheckAssertionsCount() {
		return
	}
	_, file, line, _ := runtime.Caller(2)
	t.Fatalf("too many assertions: got %d, expected 1\nat %s:%d", c, file, line)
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
	setOnlyName(name)
	t.Cleanup(func() { setOnlyName("") })
	f(t, name, fn)
}

// Test runs a subtest with guards: scope check, onlyName filter, assertion count, timeout, End check.
var Test TestFn = func(t *testing.T, name string, fn func(t *T)) {
	t.Helper()

	// guard 1: scope check
	if config.CheckScopes() && !scope.Valid(name) {
		t.Fatalf("tape: invalid scope name: %q — expected 'scope: message'", name)
	}

	mu.Lock()
	only := onlyName
	mu.Unlock()

	if only != "" && name != only {
		// Mirrors supertape's .only: non-matching tests do not run but are
		// counted as `# skip N` in the summary. A skipping subtest emits
		// the --- SKIP event the runner counts.
		if reportSkips {
			t.Run(name, func(t *testing.T) { t.Skip() })
		}
		return
	}

	t.Run(name, func(t *testing.T) {
		t.Helper()

		// guard 2: assertion count
		assertOne(t)

		tt := newT(t)

		done := make(chan struct{})
		go func() {
			defer close(done)
			fn(tt)
		}()

		// guard 3: timeout
		select {
		case <-done:
		case <-time.After(config.Timeout()):
			t.Fatalf("tape: test timed out after %s", config.Timeout())
		}

		// guard 4: t.End() check
		if config.CheckEnd() && !tt.ended {
			t.Fatal("tape: t.End() not called")
		}
	})
}
