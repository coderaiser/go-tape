package tape

import (
	"testing"

	"github.com/coderaiser/go-tape/stub"
)

type exit int

func (e exit) Run() int {
	return int(e)
}

func clean(t *testing.T) {
	failed, skipped, only := failedTests.Swap(0), skippedTests.Swap(0), onlyTests.Swap(false)
	t.Setenv("TAPE_ONLY", "")
	t.Setenv("TAPE_COUNT", "")
	t.Setenv("TAPE_COLLECT", "")
	t.Cleanup(func() {
		failedTests.Store(failed)
		skippedTests.Store(skipped)
		onlyTests.Store(only)
	})
}

func ended(code int, names ...string) (result, ran int) {
	for _, name := range names {
		CallWhenTestsEnds(name, func() int {
			ran++
			return 7
		})
	}
	return Main(exit(code)), ran
}

func TestGapsMain(t *testing.T) {
	clean(t)
	t.Setenv("TYPE_CHECK", "1")
	t.Setenv("NOT_SET", "")

	code, ran := ended(0, "TYPE_CHECK")
	unnamed, unnamedRan := ended(0, "NOT_SET")
	broken, brokenRan := ended(2, "TYPE_CHECK")
	failedTests.Store(1)
	_, failedRan := ended(0, "TYPE_CHECK")
	failedTests.Store(0)
	skippedTests.Store(1)
	_, skippedRan := ended(0, "TYPE_CHECK")
	skippedTests.Store(0)
	onlyTests.Store(true)
	_, onlyRan := ended(0, "TYPE_CHECK")
	onlyTests.Store(false)
	t.Setenv("TAPE_COLLECT", "1")
	_, collectRan := ended(0, "TYPE_CHECK")
	t.Setenv("TAPE_COLLECT", "")
	t.Setenv("TAPE_COUNT", "1")
	counted, _ := ended(0, "TYPE_CHECK")
	t.Setenv("TAPE_COUNT", "")

	expect := func(name string, result, expected []any) {
		Test(t, name, func(t *T) {
			t.DeepEqual(result, expected)
		})
	}

	expect("gaps: a hook sets the exit code", []any{code, ran}, []any{7, 1})
	expect("gaps: a hook needs its env variable", []any{unnamed, unnamedRan}, []any{0, 0})
	expect("gaps: a failed run keeps its code", []any{broken, brokenRan}, []any{2, 0})
	expect("gaps: no hook after a failure", []any{failedRan}, []any{0})
	expect("gaps: no hook after a skip", []any{skippedRan}, []any{0})
	expect("gaps: no hook after only", []any{onlyRan}, []any{0})
	expect("gaps: no hook while names are collected", []any{collectRan}, []any{0})
	expect("gaps: a hook under the runner sets the code", []any{counted}, []any{7})
}

func TestGapsStubMessage(t *testing.T) {
	called := stub.New().WithName("called")
	called.Call(1)

	Test(t, "gaps: a stub assertion with a custom message", func(t *T) {
		t.CalledWith(called, []any{1}, "custom")
	})
}
