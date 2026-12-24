# Tape [![License][LicenseIMGURL]][LicenseURL] [![Build Status][BuildStatusIMGURL]][BuildStatusURL] [![Coverage Status][CoverageIMGURL]][CoverageURL]

[BuildStatusURL]: https://github.com/coderaiser/go-tape/actions/workflows/test.yml
[BuildStatusIMGURL]: https://github.com/coderaiser/go-tape/actions/workflows/test.yml/badge.svg
[LicenseURL]: https://tldrlegal.com/license/mit-license "MIT License"
[LicenseIMGURL]: https://img.shields.io/badge/license-MIT-317BF9.svg?style=flat
[CoverageURL]: https://coveralls.io/github/coderaiser/go-tape?branch=master
[CoverageIMGURL]: https://coveralls.io/repos/coderaiser/go-tape/badge.svg?branch=master&service=github

📼 [**Supertape**](https://github.com/coderaiser/supertape) for Go — same assertions, same philosophy: one assertion per test, check for duplicates etc.

## Install

```sh
go install github.com/coderaiser/go-tape/cmd/tape@latest
```

## Usage

```sh
tape [options] [glob|path]
tape ./...
tape ./internal/...
tape 'internal/**/*_test.go'
```

The argument may be a glob of test files (quote it so the shell does not
expand it) or a go package pattern. Globs are expanded in-process and run
as their unique packages, with the progress bar counting exactly the
matched files. Fixtures in `testdata` directories are always excluded
from duplicate/`Only` scans. The default format is `progress-bar` on a
terminal and `tap` when output is piped (`-f` overrides both).

## API

Import the package aliased as `Test` to get the `Test(...)`, `Test.Only(...)`, and `Test.Skip(...)` syntax that mirrors supertape:

```go
import (
    "testing"
    . "github.com/coderaiser/go-tape"
)

func TestEqual(t *testing.T) {
    Test(t, "tape: Equal works", func(t *T) {
        t.Equal(42, 42)
        t.End()
    })
}

func TestNotEqual(t *testing.T) {
    Test(t, "tape: NotEqual works", func(t *T) {
        t.NotEqual(1, 2)
        t.End()
    })
}

func TestOk(t *testing.T) {
    Test(t, "tape: Ok works", func(t *T) {
        t.Ok(true)
        t.End()
    })
}

func TestNotOk(t *testing.T) {
    Test(t, "tape: NotOk works", func(t *T) {
        t.NotOk(false)
        t.End()
    })
}

func TestDeepEqual(t *testing.T) {
    Test(t, "tape: DeepEqual works", func(t *T) {
        t.DeepEqual([]int{1, 2}, []int{1, 2})
        t.End()
    })
}

func TestMatch(t *testing.T) {
    Test(t, "tape: Match works", func(t *T) {
        t.Match("hello 123", `hello \d+`)
        t.End()
    })
    func TestMatch(t *testing.T) {
    Test(t, "tape: Match: RegExp", func(t *T) {
        t.Match("hello 123", regexp.MustCompile(`hello \d+`))
        t.End()
    })
    Test(t, "tape: Match: string", func(t *T) {
        t.Match("hello 123", `hello`)
        t.End()
    })
}

}

func TestComment(t *testing.T) {
    Test(t, "tape: Comment does not count as assertion", func(t *T) {
        t.Comment("just a note")
        t.Ok(true)
        t.End()
    })
}
```

### Test.Only

Run a single test, skipping all others — identical to supertape's `test.only`:

```go
func TestParser(t *testing.T) {
    Test.Only(t, "parser: run action", func(t *T) {
        t.Ok(true)
        t.End()
    })
    Test(t, "parser: other test", func(t *T) {
        // skipped — only the above runs
        t.Ok(true)
        t.End()
    })
}
```

`tape` finds `Test.Only` calls in the source and passes the names to the test binary in `TAPE_ONLY`.
When a name is not a string literal, `tape` first runs the tests once only to collect the names.

### Test.Skip

Skip a single test without removing it:

```go
func TestParser(t *testing.T) {
    Test.Skip(t, "parser: known broken", func(t *T) {
        t.Ok(false) // never runs
        t.End()
    })
    Test(t, "parser: works fine", func(t *T) {
        t.Ok(true)
        t.End()
    })
}
```

### Extend

Create a custom assertion type that wraps `*Test.T`:

```go
type MyT struct{ *T }

func (t *MyT) FileExists(path string) {
    t.TB().Helper()
    _, err := os.Stat(path)
    t.NotOk(err)
}

var MyTest = Extend(func(base *Test.T) *MyT {
    return &MyT{T: base}
})

func TestFiles(t *testing.T) {
    MyTest(t, "files: config exists", func(t *MyT) {
        t.FileExists("config.toml")
        t.End()
    })
}
```

### Options for one test

```go
Test(t, "parser: slow", func(t *T) {
    t.Ok(true)
    t.End()
}, Options{Timeout: time.Minute, CheckAssertionsCount: CheckOff})
```

### Messages, stubs and named operators

Each operator accepts an optional message: `t.Equal(result, expected, "should be the same")`.

```go
fn := stub.New().WithName("fn")
fn.Call(1)

t.CalledWith(fn, []any{1})
```

Stub operators: `CalledWith`, `CalledWithNoArgs`, `NotCalled`, `CalledOnce`, `CalledTwice`, `CalledCount`,
`CalledBefore`, `CalledAfter`, `CalledInOrder`.

An extension reports a named operator with `t.Operator("isThree", BuiltinOperators.Equal(value, 3))`, where the second argument is a `Result`.

### Run state

`IsOnlyTests`, `IsSkipTests` and `IsFailTests` report the state of the test binary.

### `CallWhenTestsEnds`

```go
func TestMain(m *testing.M) {
    CallWhenTestsEnds("TYPE_CHECK", func() int {
        fmt.Println("tests ends without 'skip' and 'only'")

        return 0
    })

    os.Exit(Main(m))
}
```

The callback runs only when the `TYPE_CHECK` environment variable is set, and the tests of the package had no failure, `Skip` or `Only`.
The returned number is the exit code.

## Custom formatters

`tape -f name` starts `tape-formatter-name` from `PATH` and writes each event to its stdin as one JSON line.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | passed, or no file matches |
| `1` | tests failed |
| `2` | stopped with Ctrl+C |
| `3` | build, load or unhandled error |
| `4` | invalid option or format |
| `5` | skipped tests with `TAPE_CHECK_SKIPPED=1` |

## CLI

```
Usage: go-tape [options] [glob|path]

Options:
  -h                           display this help and exit
  -v                           output version information and exit
  -f, --format format          use a specific output format
                               default: progress-bar on a terminal (tap when piped, fail on CI)
                               values: tap|progress-bar|short|fail|time|json-lines
  --no-check-scopes            do not check that messages contain scope: 'scope: message'
  --no-check-assertions-count  do not check that assertion count is no more than 1
  --no-check-duplicates        do not check messages for duplicates
```

## Environment variables

| Variable | Description |
|---|---|
| `TAPE_PROGRESS_BAR` | Force progress bar on (`1`) or off (`0`) |
| `TAPE_PROGRESS_BAR_MIN` | Minimum test count to show progress bar (default: `100`) |
| `TAPE_PROGRESS_BAR_COLOR` | Progress bar color — hex (`#f9d472`) or ANSI escape |
| `TAPE_PROGRESS_BAR_STACK` | Set to `0` to hide error stack traces |
| `TAPE_TERM_WIDTH` | Override terminal width for the progress bar |
| `TAPE_TIMEOUT` | Per-test timeout (default: `3s`, e.g. `TAPE_TIMEOUT=30s`) |
| `TAPE_CHECK_SCOPES` | Set to `0` to disable scope format check |
| `TAPE_CHECK_ASSERTIONS_COUNT` | Set to `0` to allow more than one assertion per test |
| `TAPE_CHECK_END` | Set to `1` to require `t.End()` |
| `TAPE_CHECK_SKIPPED` | Set to `1` to exit with error when skipped tests exist |
| `TAPE_CHECK_DUPLICATES` | Set to `0` to disable the duplicate check |
| `TAPE_TIME` | Force the `time` bar on (`1`) or off (`0`) |
| `TAPE_TIME_MIN` | Minimum test count to show the `time` bar (default: `100`) |
| `TAPE_TIME_COLOR` | Color of the `time` bar |
| `TAPE_TIME_STACK` | Set to `0` to hide error stack traces |
| `TAPE_JSON_LINES_FAIL` | Set to `1` to print only failures and the summary in `json-lines` |
| `TAPE_TIME_CLOCK` | Override the clock emoji used by the `time` formatter |

## Ctrl+C

As supertape, in an interactive terminal `Ctrl+C` lets the current test end, runs one more test with the
number of the last test, prints the summary and exits with `2`. A second `Ctrl+C` changes nothing.

## License

MIT
