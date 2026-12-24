package main

import (
	"os"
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
	crashCode, crash, _ := output("-f", "tap", "./testdata/crash/...")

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
	expect("gaps: a crash of the binary is a failure", crash, "panic: in a goroutine")

	Test(t, "gaps: a crash exits 1", func(t *T) {
		t.Equal(crashCode, 1)
	})
}
