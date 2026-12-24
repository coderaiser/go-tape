package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/coderaiser/go-tape"

	"github.com/BurntSushi/toml"
	"github.com/coderaiser/go-coverage"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
	"github.com/coderaiser/go-tape/internal/config"
	"github.com/coderaiser/go-tape/internal/formatter"
	"github.com/coderaiser/go-tape/internal/formatter_tap"
	"github.com/coderaiser/go-tape/internal/stream"
	"github.com/coderaiser/go-tape/internal/tapeconfig"
)

//go:embed help.toml
var helpToml []byte

type helpConfig struct {
	Usage   struct{ Text string }
	Options []struct {
		Flag string
		Desc string
		Note string
	}
	Env []struct {
		Name string
		Desc string
	}
}

func loadUsage() string {
	var cfg helpConfig
	if err := toml.Unmarshal(helpToml, &cfg); err != nil {
		return `Usage: tape [options] [path]`
	}
	var sb strings.Builder
	sb.WriteString(cfg.Usage.Text + "\n\nOptions:\n")
	for _, o := range cfg.Options {
		fmt.Fprintf(&sb, "  %-28s %s\n", o.Flag, o.Desc)
		if o.Note != "" {
			fmt.Fprintf(&sb, "                               %s\n", o.Note)
		}
	}
	sb.WriteString("\nEnvironment variables:\n")
	for _, e := range cfg.Env {
		fmt.Fprintf(&sb, "  %-36s %s\n", e.Name, e.Desc)
	}
	sb.WriteString("\n")
	return sb.String()
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func restoreEnv(name, value string, wasSet bool) {
	if wasSet {
		_ = os.Setenv(name, value)
		return
	}
	_ = os.Unsetenv(name)
}

func run(args []string, stdout, stderr io.Writer) int {
	covOpts, args := preprocess(args)

	flags := flag.NewFlagSet("tape", flag.ContinueOnError)
	format := flags.String("f", "", "output format: tap|progress-bar|short|fail|time|json-lines|debug")
	flags.StringVar(format, "format", "", "output format (alias for -f)")

	var help bool
	flags.BoolVar(&help, "h", false, "display this help and exit")
	flags.BoolVar(&help, "help", false, "display this help and exit")

	var ver bool
	flags.BoolVar(&ver, "v", false, "output version information and exit")
	flags.BoolVar(&ver, "version", false, "output version information and exit")

	noCheckScopes := flags.Bool("no-check-scopes", false, "do not check scope format")
	noCheckAssertions := flags.Bool("no-check-assertions-count", false, "do not check assertion count")
	noCheckDuplicates := flags.Bool("no-check-duplicates", false, "do not check for duplicates")
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		if _, werr := fmt.Fprintf(stderr, "tape: %v\n", err); werr != nil {
			log.Fatal(werr)
		}
		return 4
	}

	switch *format {
	case "", "tap", "progress-bar", "short", "fail", "time", "json-lines", "debug":
	default:
		_, _ = fmt.Fprintf(stderr, "tape: unknown format: %q\n", *format)
		return 4
	}

	if help {
		if _, err := fmt.Fprint(stdout, loadUsage()); err != nil {
			log.Fatal(err)
		}
		return 0
	}
	if ver {
		version := tape.TapeVersionLine()
		if _, err := fmt.Fprintln(stdout, version); err != nil {
			log.Fatal(err)
		}
		return 0
	}
	if *noCheckScopes {
		if err := os.Setenv("TAPE_CHECK_SCOPES", "0"); err != nil {
			_, _ = fmt.Fprintf(stderr, "tape: setenv: %v\n", err)
			return 1
		}
	}
	if *noCheckAssertions {
		if err := os.Setenv("TAPE_CHECK_ASSERTIONS_COUNT", "0"); err != nil {
			_, _ = fmt.Fprintf(stderr, "tape: setenv: %v\n", err)
			return 1
		}
	}

	sel, err := resolveSelections(flags.Args())
	if err != nil {
		if _, werr := fmt.Fprintf(stderr, "tape: %v\n", err); werr != nil {
			log.Fatal(werr)
		}
		return 2
	}
	dir := sel.dir

	tcfg := tapeconfig.Load(dir)
	exclude := tcfg.Test.Exclude

	if err := tapeast.LoadExtended(dir, exclude); err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: scan Extend: %v\n", err)
		return 1
	}

	var dups []tapeast.Duplicate
	if !*noCheckDuplicates && config.CheckDuplicates() {
		var err error
		dups, err = tapeast.FindDuplicates(dir, exclude)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tape: scan duplicates: %v\n", err)
			return 1
		}
	}

	// count tests for progress bar total — from the exact glob matches
	// when globs were given, otherwise from the scan directory
	total := 0
	if len(sel.files) > 0 {
		total, err = tapeast.CountTestsInFiles(sel.files)
	} else {
		total, err = tapeast.CountTestsInTestFiles(dir, exclude)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: count tests: %v\n", err)
		return 1
	}

	// find Only calls — restrict run if any found
	onlyCalls, err := tapeast.FindOnlyCalls(dir, exclude)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: scan Only: %v\n", err)
		return 1
	}

	calls, err := tapeast.FindTestsWithLocations(dir, exclude)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: count tests: %v\n", err)
		return 1
	}
	if len(sel.files) == 0 {
		total = len(calls)
	}

	names := make([]string, len(onlyCalls))
	for i, c := range onlyCalls {
		names[i] = c.Name
	}
	if len(names) > 0 {
		total = len(names)
	}
	counted, wasCounted := os.LookupEnv("TAPE_COUNT")
	if err := os.Setenv("TAPE_COUNT", "1"); err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: setenv: %v\n", err)
		return 1
	}
	defer restoreEnv("TAPE_COUNT", counted, wasCounted)

	previous, wasSet := os.LookupEnv("TAPE_ONLY")
	if err := os.Setenv("TAPE_ONLY", strings.Join(names, "\n")); err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: setenv: %v\n", err)
		return 1
	}
	defer restoreEnv("TAPE_ONLY", previous, wasSet)

	goArgs := append([]string{"test", "-json", "-v"}, sel.pkgs...)

	var coverTmp *os.File
	if covOpts.enabled {
		var terr error
		coverTmp, terr = os.CreateTemp("", "tape-coverage-*.out")
		if terr != nil {
			_, _ = fmt.Fprintf(stderr, "tape: create coverprofile: %v\n", terr)
			return 1
		}
		defer os.Remove(coverTmp.Name())
		defer coverTmp.Close()
		goArgs = append(goArgs, "-coverprofile="+coverTmp.Name(), "-covermode=atomic")
	}

	d := formatter.New(*format, stdout, total)

	if *format == "debug" {
		fmt.Fprintf(stderr, "[tape:debug] path:   %s\n", strings.Join(sel.pkgs, " "))
		fmt.Fprintf(stderr, "[tape:debug] dir:    %s\n", dir)
		fmt.Fprintf(stderr, "[tape:debug] total:  %d\n", total)
		fmt.Fprintf(stderr, "[tape:debug] only:   %d\n", len(onlyCalls))
		fmt.Fprintf(stderr, "[tape:debug] dups:   %d\n", len(dups))
		fmt.Fprintf(stderr, "[tape:debug] args:   %s\n", strings.Join(append([]string{"go"}, goArgs...), " "))
	}

	watched, err := watchInterrupt(isInteractive())
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: %v\n", err)
		return 1
	}
	defer watched.close()

	stopFile, hadStopFile := os.LookupEnv("TAPE_STOP_FILE")
	if err := os.Setenv("TAPE_STOP_FILE", watched.path()); err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: setenv: %v\n", err)
		return 1
	}
	defer restoreEnv("TAPE_STOP_FILE", stopFile, hadStopFile)

	var setup func(*exec.Cmd)
	if watched.active {
		setup = detach
	}
	ch, err := stream.Start(total, setup, goArgs...)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tape: %v\n", err)
		return 1
	}

	var lastCount, lastFailed, skippedCount, passedCount int
	buildFailed := 0
	var buildErrors []stream.Event
	var packageErrors []stream.Event

	for e := range ch {
		if e.Type == stream.TypeTestEnd {
			if e.Skipped {
				skippedCount++
				continue
			}
			if !e.Fail && !e.Empty {
				passedCount++
			}
			lastCount = e.Count
			lastFailed = e.Failed
		}
		if e.Type == stream.TypeBuildError {
			buildFailed++
			buildErrors = append(buildErrors, e)
		}
		if e.Type == stream.TypePackageError {
			packageErrors = append(packageErrors, e)
		}
		d.Emit(e)
	}

	if *format == "debug" {
		fmt.Fprintf(stderr, "[tape:debug] lastCount=%d lastFailed=%d total=%d skipped=%d\n",
			lastCount, lastFailed, total, skippedCount)
	}

	// skipped count comes from actual go test skip events, not the difference
	// between the AST scan total and the number of test-end events. The two
	// counts diverge whenever a package fails to build, has build tags that
	// exclude files, or is excluded by the caller — those fake the old
	// `total - lastCount` arithmetic into phantom skips.
	skipped := skippedCount

	if len(dups) > 0 {
		tap := formatter_tap.New()
		for i, dup := range dups {
			first := dup.Locations[0]
			second := dup.Locations[1]
			fmt.Fprint(stdout, tap.Event(stream.Event{
				Type:     stream.TypeFail,
				Count:    lastCount + i + 1,
				Test:     dup.Name,
				Message:  fmt.Sprintf("duplicate test name: %q", dup.Name),
				Operator: "fail",
				At: fmt.Sprintf("at %s:%d (first)\n    at %s:%d (second)",
					first.File, first.Line, second.File, second.Line),
				ErrorStack: fmt.Sprintf("Error: duplicate test name: %q\n    at findDuplicates (tape)", dup.Name),
			}))
		}
	}
	lastFailed += len(dups) + len(packageErrors)

	stopped := watched.stopped.Load()
	if stopped {
		d.Stop(lastCount)
	}
	d.End(passedCount, lastFailed, skipped)

	if covOpts.enabled && !stopped && lastFailed == 0 && buildFailed == 0 {
		reportPath := ""
		if covOpts.report {
			reportPath = covOpts.path
		}
		if _, err := coverTmp.Seek(0, 0); err != nil {
			_, _ = fmt.Fprintf(stderr, "tape: seek coverprofile: %v\n", err)
			return 1
		}
		if err := coverage.ProcessProfileWithConfig(coverTmp, covOpts.format, reportPath, tcfg.Coverage.Exclude, stdout); err != nil {
			if !errors.Is(err, coverage.ErrUncovered) {
				_, _ = fmt.Fprintf(stderr, "tape: coverage: %v\n", err)
				return 1
			}
			return 1
		}
		if _, err := fmt.Fprintln(stdout, "💪 coverage 100%, good job!"); err != nil {
			return 1
		}
	}

	if stopped {
		return 2
	}
	if buildFailed > 0 {
		_, _ = fmt.Fprintf(stderr, "tape: build failed — tests did not run\n\n")
		for _, e := range buildErrors {
			_, _ = fmt.Fprintf(stderr, "  %s:\n%s\n", e.Package, e.Output)
		}
		return 1
	}
	if lastFailed > 0 {
		return 1
	}
	if config.CheckSkipped() && skipped > 0 {
		return 5
	}
	return 0
}
