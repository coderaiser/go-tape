package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func output(args ...string) (int, string, string) {
	var out, errOut strings.Builder
	only, hasOnly := os.LookupEnv("TAPE_ONLY")
	os.Unsetenv("TAPE_ONLY")
	code := run(args, &out, &errOut)
	if hasOnly {
		os.Setenv("TAPE_ONLY", only)
	}
	return code, out.String(), errOut.String()
}

func TestGapsRun(t *testing.T) {
	_, gaps, _ := output("-f", "tap", "./testdata/gaps/...")
	_, lines, _ := output("-f", "json-lines", "./testdata/gaps/...")
	crashCode, crash, _ := output("-f", "tap", "./testdata/crash/...")
	onlyCode, only, _ := output("-f", "tap", "./testdata/dynamiconly/...")

	expect := func(name, actual, part string) {
		Test(t, name, func(t *T) {
			t.Ok(strings.Contains(actual, part))
		})
	}

	expect("gaps: tap starts with the version", gaps, "TAP version 13")
	expect("gaps: a name from a loop is shown", gaps, "# loop: a")
	expect("gaps: a comment and the output are kept", gaps, "# hello")
	expect("gaps: output of a test case", gaps, "printed by the test")
	expect("gaps: ok shows the assertion message", gaps, "ok 1 should be truthy")
	expect("gaps: a duplicate from a loop fails", gaps, "not ok 4 Duplicate at file://")
	expect("gaps: a plain failure keeps its message", gaps, "plain failure")
	expect("gaps: a custom message", gaps, "my message")
	expect("gaps: a location in a sub package", gaps, "testdata/gaps/sub/gaps_test.go:")
	expect("gaps: a diff is in the block", gaps, "diff: |-")
	expect("gaps: a panic is a failure", gaps, "Error: boom")
	expect("gaps: a timeout is a failure", gaps, "timeout")
	expect("gaps: json-lines has the summary of supertape", lines, `"passed":`)
	expect("gaps: a crash of the binary is a failure", crash, "panic: in a goroutine")
	expect("gaps: only with a variable filters the run", only, "# pass 1")

	Test(t, "gaps: a crash exits 1", func(t *T) {
		t.Equal(crashCode, 1)
	})
	Test(t, "gaps: only with a variable exits 0", func(t *T) {
		t.Equal(onlyCode, 0)
	})
}

func TestGapsExitCodes(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module broken\n\ngo 1.25.0\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "x_test.go"), []byte("package broken\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { missing }\n"), 0o600)
	old, _ := os.Getwd()
	os.Chdir(dir)
	buildCode, _, _ := output("./...")
	badCode, _, _ := output("./nope")
	noneCode, _, _ := output("nope*_test.go")
	os.Chdir(old)
	optionCode, _, message := output("--formt", "tap")

	Test(t, "gaps: a build error exits 3", func(t *T) {
		t.Equal(buildCode, 3)
	})
	Test(t, "gaps: a bad path exits 3", func(t *T) {
		t.Equal(badCode, 3)
	})
	Test(t, "gaps: no match exits 0", func(t *T) {
		t.Equal(noneCode, 0)
	})
	Test(t, "gaps: an unknown option exits 4", func(t *T) {
		t.Equal(optionCode, 4)
	})
	Test(t, "gaps: an unknown option gets a hint", func(t *T) {
		t.Match(message, "Perhaps you meant `--format`")
	})
}

func TestGapsTotalOfLoop(t *testing.T) {
	_, lines, _ := output("-f", "json-lines", "./testdata/loop")

	Test(t, "gaps: the total counts each name of a loop", func(t *T) {
		t.Match(lines, `"total":5`)
	})
}

func TestGapsEnds(t *testing.T) {
	t.Setenv("TAPE_TESTDATA_ENDS", "1")
	code, printed, _ := output("-f", "tap", "./testdata/ends")

	Test(t, "gaps: a hook sets the exit code of the runner", func(t *T) {
		t.Equal(code, 7)
	})
	Test(t, "gaps: the output of a hook is kept", func(t *T) {
		t.Match(printed, "tests ends\n")
	})
}
