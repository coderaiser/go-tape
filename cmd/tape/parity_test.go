package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
)

type outcome struct {
	code int
	out  string
}

func runTape(args ...string) outcome {
	var out, errOut strings.Builder
	only, hasOnly := os.LookupEnv("TAPE_ONLY")
	os.Unsetenv("TAPE_ONLY")
	code := run(args, &out, &errOut)
	if hasOnly {
		os.Setenv("TAPE_ONLY", only)
	}
	return outcome{code, out.String()}
}

func TestParityRun(t *testing.T) {
	panics := runTape("-f", "tap", "./testdata/panics/...")
	only := runTape("-f", "tap", "./testdata/only/...")
	duplicates := runTape("-f", "tap", "./testdata/duplicates/...")

	counting := runTape("-f", "tap", "./testdata/counting/...")

	Test(t, "main: counting: every assertion is a test", func(t *T) {
		t.Match(counting.out, "not ok 3 Only one assertion per test allowed, looks like you have more\n  ---\n    operator: fail\n")
		t.End()
	})
	Test(t, "main: counting: summary", func(t *T) {
		t.Match(counting.out, "# pass 3\n# fail 1")
		t.End()
	})
	Test(t, "main: panic: fails and runs the next test", func(t *T) {
		t.Match(panics.out, "# pass 1\n# fail 1")
		t.End()
	})
	Test(t, "main: panic: exit code", func(t *T) {
		t.Equal(panics.code, 1)
		t.End()
	})
	Test(t, "main: only: runs a name with parens and reports skips", func(t *T) {
		t.Match(only.out, "# pass 1\n# skip 2")
		t.End()
	})
	Test(t, "main: duplicates: tests run before the failure", func(t *T) {
		t.Match(duplicates.out, "# pass 2\n# fail 1")
		t.End()
	})
	Test(t, "main: unknown format exits 1", func(t *T) {
		t.Equal(runTape("-f", "nope").code, 1)
		t.End()
	})
	Test(t, "main: unknown option exits 4", func(t *T) {
		t.Equal(runTape("--nope").code, 4)
		t.End()
	})
}

func TestParityHelp(t *testing.T) {
	help := runTape("--help")

	Test(t, "main: help: long flags of supertape", func(t *T) {
		t.Match(help.out, "\nOptions\n   -h, --help                  display this help and exit\n   -v, --version ")
		t.End()
	})
}

func TestParityShortReport(t *testing.T) {
	Test(t, "main: report has no short flag", func(t *T) {
		t.Equal(runTape("-r").code, 4)
		t.End()
	})
}

func TestParityNoWorker(t *testing.T) {
	result := runTape("--no-worker", "-f", "tap", "./testdata/counting/...")

	Test(t, "main: no-worker is accepted", func(t *T) {
		t.Match(result.out, "# pass 3")
		t.End()
	})
}

func TestParityLocalExtend(t *testing.T) {
	result := runTape("-f", "json-lines", "./testdata/local/...")

	Test(t, "main: extend: a local Extend is in total", func(t *T) {
		t.Match(result.out, `{"count":1,"total":1,"failed":1,"test":"local: extend"}`)
		t.End()
	})
}

func TestParityDuplicateOrder(t *testing.T) {
	result := runTape("-f", "tap", "./testdata/duplicates/...")

	Test(t, "main: duplicates: reported after the first test", func(t *T) {
		t.Match(result.out, `ok 1 should be truthy\nnot ok 2 Duplicate at file://`)
		t.End()
	})
}

func TestParityValidationStack(t *testing.T) {
	result := runTape("-f", "json-lines", "./testdata/counting/...")

	Test(t, "main: validation: a failure has no stack frame", func(t *T) {
		t.Match(result.out, `"errorStack":"Error: Only one assertion per test allowed, looks like you have more\\n"`)
		t.End()
	})
}

func TestParityAfterEnd(t *testing.T) {
	result := runTape("-f", "tap", "./testdata/misuse/...")

	Test(t, "main: after end: the location is the operator", func(t *T) {
		t.Match(result.out, `at Object\.ok \(file://.*t\.go:\d+\)`)
		t.End()
	})
	Test(t, "main: end twice: the location is end", func(t *T) {
		t.Match(result.out, `at Object\.end \(file://.*t\.go:\d+\)`)
		t.End()
	})
}

func TestParityExtendHelper(t *testing.T) {
	result := runTape("-f", "json-lines", "./testdata/local/...")

	Test(t, "main: extend: the location is the call of the helper", func(t *T) {
		t.Match(result.out, regexp.MustCompile(`"at":"at file://[^"]*local_test\.go:22"`))
		t.End()
	})
	Test(t, "main: extend: the operator is the helper", func(t *T) {
		t.Match(result.out, `"operator":"isOne"`)
		t.End()
	})
}

func TestParityPanicLocation(t *testing.T) {
	result := runTape("-f", "json-lines", "./testdata/panics/...")

	Test(t, "main: panic: the location is the test", func(t *T) {
		t.Match(result.out, regexp.MustCompile(`"at":"at file://[^"]*panics_test\.go:10"`))
		t.End()
	})
}

func TestParityDiffOutput(t *testing.T) {
	result := runTape("-f", "json-lines", "./testdata/local/...")

	Test(t, "main: json-lines: output has the diff header", func(t *T) {
		t.Match(result.out, regexp.MustCompile(`"output":"      diff: \|-\\n      - 1\\n      \+ 2"`))
		t.End()
	})
}
