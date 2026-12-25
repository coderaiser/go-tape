package stream

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	tapeast "github.com/coderaiser/go-tape/internal/ast"
	"github.com/coderaiser/go-tape/internal/config"
)

// Event type constants (kebab-case, matching json-lines protocol).
const (
	TypeTest         = "test"
	TypeOutput       = "output"
	TypeTestEnd      = "test-end"
	TypeFail         = "fail"
	TypeUnknownFail  = "unknown-fail"
	TypeComment      = "comment"
	TypeBuildError   = "build-error"
	TypePackageError = "package-error" // package failed for any non-build reason (network, panic, etc.)
	TypeEnd          = "end"
	TypeExit         = "exit"
)

// Event is a single typed event emitted by the stream parser.
type Event struct {
	Type string `json:"type"`

	// test-end + fail + unknown-fail + comment
	Test    string `json:"test,omitempty"`
	Count   int    `json:"count,omitempty"`
	Total   int    `json:"total,omitempty"`
	Failed  int    `json:"failed,omitempty"`
	Skipped bool   `json:"skipped,omitempty"` // true when go test reported this test as skipped
	Fail    bool   `json:"fail,omitempty"`
	Block   int    `json:"block,omitempty"`
	Empty   bool   `json:"empty,omitempty"`
	Partial bool   `json:"partial,omitempty"`

	// fail fields (from TAPE: sentinel)
	Message    string `json:"message,omitempty"`
	Operator   string `json:"operator,omitempty"`
	Result     any    `json:"result,omitempty"`
	Expected   any    `json:"expected,omitempty"`
	Output     string `json:"output,omitempty"`
	At         string `json:"at,omitempty"`
	ErrorStack string `json:"error-stack,omitempty"`

	// build-error (also uses Output)
	Package string `json:"package,omitempty"`
}

// goEvent is the raw go test -json line shape.
type goEvent struct {
	Action  string
	Package string
	Test    string
	Output  string
	Elapsed float64
}

// tapeLine is the JSON payload after the TAPE: prefix.
type tapeLine struct {
	Message  string `json:"message"`
	Operator string `json:"operator"`
	Result   any    `json:"result"`
	Expected any    `json:"expected"`
	Output   string `json:"output"`
	At       string `json:"at"`
	Stack    string `json:"stack"`
}

type testName struct {
	Name      string `json:"name"`
	At        string `json:"at"`
	Duplicate bool   `json:"duplicate"`
}

// execCommand is overridable in tests to inject Command failures.
var execCommand = exec.Command

// Run executes go test -json [args] and returns a channel of Events.
// The channel is closed when the process exits.
// total is the pre-counted number of tape tests (from AST scan).
func Run(total int, args ...string) (<-chan Event, error) {
	return Start(total, nil, args...)
}

func Start(total int, setup func(*exec.Cmd), args ...string) (<-chan Event, error) {
	return StartWith(total, setup, nil, args...)
}

func StartWith(total int, setup func(*exec.Cmd), duplicates map[string]tapeast.Duplicate, args ...string) (<-chan Event, error) {
	cmd := execCommand("go", args...)
	if setup != nil {
		setup(cmd)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var errors bytes.Buffer
	cmd.Stderr = &errors
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	parsed := make(chan Event)
	go parse(stdout, total, duplicates, parsed)

	ch := make(chan Event)
	go func() {
		defer close(ch)
		failed := false
		for e := range parsed {
			switch e.Type {
			case TypeFail, TypeUnknownFail, TypeBuildError, TypePackageError:
				failed = true
			case TypeExit:
				failed = failed || e.Count != 0
			}
			ch <- e
		}
		if err := cmd.Wait(); err != nil && !failed {
			ch <- Event{Type: TypePackageError, Package: "go test", Output: errors.String() + err.Error()}
		}
	}()
	return ch, nil
}

// Parse reads a go test -json stream and emits typed Events.
// Pure — no exec. Used directly in tests.
func Parse(r io.Reader, total int) <-chan Event {
	ch := make(chan Event)
	go parse(r, total, nil, ch)
	return ch
}

// parse is the shared goroutine body.
func parse(r io.Reader, total int, duplicates map[string]tapeast.Duplicate, ch chan<- Event) {
	defer close(ch)
	p := &parser{
		ch:       ch,
		total:    total,
		known:    duplicates,
		tests:    make(map[string][]string),
		packages: make(map[string][]string),
		broken:   make(map[string]bool),
		reported: make(map[string]bool),
		names:    make(map[string]string),
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	for scanner.Scan() {
		var ge goEvent
		if err := json.Unmarshal(scanner.Bytes(), &ge); err != nil {
			continue
		}
		if ge.Test == "" {
			p.packageEvent(ge)
			continue
		}
		p.testEvent(ge)
	}
}

type parser struct {
	ch       chan<- Event
	total    int
	count    int
	failed   int
	block    int
	tests    map[string][]string
	packages map[string][]string
	broken   map[string]bool
	reported map[string]bool
	names    map[string]string
	known    map[string]tapeast.Duplicate
	holding  bool
	held     []Event
}

func (p *parser) send(e Event) {
	if p.holding {
		p.held = append(p.held, e)
		return
	}
	p.ch <- e
}

func (p *parser) release() {
	last := len(p.held) - 1
	for i, e := range p.held {
		e.Partial = e.Type == TypeTestEnd && i != last
		p.ch <- e
	}
	p.held, p.holding = nil, false
}

func (p *parser) packageEvent(ge goEvent) {
	switch ge.Action {
	case "output":
		if before, code, found := strings.Cut(ge.Output, "TAPE_EXIT:"); found {
			p.ended(ge.Package, before, code)
			return
		}
		p.packages[ge.Package] = append(p.packages[ge.Package], ge.Output)
	case "fail":
		raw := strings.Join(p.packages[ge.Package], "")
		delete(p.packages, ge.Package)
		p.crashed(ge.Package)
		if p.broken[ge.Package] && !strings.Contains(raw, "panic:") {
			return
		}
		kind := TypePackageError
		if strings.Contains(raw, "[build failed]") {
			kind = TypeBuildError
		}
		p.ch <- Event{Type: kind, Package: ge.Package, Output: raw}
	}
}

func (p *parser) ended(pkg, last, code string) {
	_, printed, _ := strings.Cut(strings.Join(p.packages[pkg], "")+last, "TAPE_ENDS:\n")
	delete(p.packages, pkg)
	if printed = strings.TrimRight(printed, "\n"); printed != "" {
		p.ch <- Event{Type: TypeOutput, Package: pkg, Output: printed}
	}
	status, _ := strconv.Atoi(strings.TrimSpace(code))
	p.broken[pkg] = p.broken[pkg] || status != 0
	p.ch <- Event{Type: TypeExit, Package: pkg, Count: status}
}

func (p *parser) crashed(pkg string) {
	var keys []string
	for key, outputs := range p.tests {
		if strings.HasPrefix(key, pkg+" ") && strings.Contains(strings.Join(outputs, ""), "panic:") {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	for _, key := range keys {
		label := strings.TrimPrefix(key, pkg+" ")
		p.broken[pkg] = true
		p.unknown(pkg, decodeTestName(label), p.tests[key])
		delete(p.tests, key)
	}
}

func (p *parser) testEvent(ge goEvent) {
	key := ge.Package + " " + ge.Test
	switch ge.Action {
	case "output":
		p.tests[key] = append(p.tests[key], ge.Output)
	case "pass", "fail", "skip":
		outputs := p.tests[key]
		delete(p.tests, key)
		if !strings.Contains(ge.Test, "/") {
			p.topLevel(ge, outputs)
			return
		}
		p.subtest(ge, outputs)
	}
}

func top(ge goEvent) string {
	name, _, _ := strings.Cut(ge.Test, "/")
	return ge.Package + " " + name
}

func (p *parser) topLevel(ge goEvent, outputs []string) {
	if ge.Action != "fail" || p.reported[top(ge)] {
		return
	}
	p.broken[ge.Package] = true
	p.unknown(ge.Package, ge.Test, outputs)
}

func (p *parser) unknown(pkg, label string, outputs []string) {
	p.count++
	p.failed++
	p.block++
	p.send(Event{
		Type:     TypeUnknownFail,
		Test:     label,
		Package:  pkg,
		Count:    p.count,
		Operator: "fail",
		Output:   userOutput(outputs),
	})
	p.end(label, true, false)
}

func (p *parser) passed(label, message string) {
	if message == "" {
		message = label
	}
	p.send(p.testEnd(label, message, false, false))
}

func (p *parser) end(label string, fail, empty bool) {
	p.send(p.testEnd(label, "", fail, empty))
}

func (p *parser) testEnd(label, message string, fail, empty bool) Event {
	return Event{
		Type:    TypeTestEnd,
		Message: message,
		Test:    label,
		Count:   p.count,
		Total:   p.total,
		Failed:  p.failed,
		Fail:    fail,
		Empty:   empty,
		Block:   blockOf(p.block, p.count),
	}
}

func (p *parser) subtest(ge goEvent, outputs []string) {
	label := decodeTestName(ge.Test)
	parsed := parseOutput(outputs)
	if parsed.name != nil {
		label = parsed.name.Name
	}
	asserts := parsed.asserts
	if ge.Action == "pass" {
		asserts = slices.DeleteFunc(asserts, func(a assert) bool { return a.tape != nil })
	}
	if strings.Count(ge.Test, "/") > 1 && !parsed.isBlock && !strings.Contains(label, "/") {
		return
	}

	if ge.Action == "skip" {
		p.send(Event{Type: TypeTestEnd, Test: label, Count: p.count, Total: p.total, Failed: p.failed, Skipped: true})
		return
	}

	p.holding = true
	defer p.release()

	p.block++
	if isLast(outputs) {
		p.count = max(p.total-1, 0)
		p.block = p.total
	}
	if ge.Action == "fail" {
		p.broken[ge.Package] = true
		p.reported[top(ge)] = true
	}

	reported := slices.ContainsFunc(asserts, func(a assert) bool { return a.tape != nil })
	unknown := ge.Action == "fail" && !reported
	if unknown && len(asserts) == 0 {
		p.block--
		p.unknown(ge.Package, label, outputs)
		return
	}

	p.started(ge.Package, label, parsed.isBlock)
	for _, comment := range parsed.comments {
		p.send(Event{Type: TypeComment, Test: label, Message: comment})
	}
	if parsed.name != nil {
		if out := userOutput(outputs); out != "" {
			p.send(Event{Type: TypeOutput, Test: label, Output: out})
		}
	}

	for _, a := range asserts {
		p.count++
		if a.tape == nil {
			p.passed(label, a.message)
			continue
		}
		p.failed++
		p.send(Event{
			Type:       TypeFail,
			Test:       label,
			Package:    ge.Package,
			Count:      p.count,
			Message:    a.tape.Message,
			Operator:   a.tape.Operator,
			Result:     a.tape.Result,
			Expected:   a.tape.Expected,
			Output:     a.tape.Output,
			At:         a.at,
			ErrorStack: a.tape.Stack,
		})
		p.end(label, true, false)
	}

	switch {
	case unknown:
		p.unknown(ge.Package, label, outputs)
	case len(asserts) == 0 && parsed.isBlock:
		p.end(label, false, true)
	case len(asserts) == 0:
		p.count++
		p.passed(label, label)
	}

	p.duplicate(ge.Package, label, parsed.name)
}

func (p *parser) started(pkg, label string, isBlock bool) {
	if isBlock {
		p.send(Event{Type: TypeTest, Test: label, Package: pkg})
	}
}

func (p *parser) duplicate(pkg, label string, name *testName) {
	if name == nil || !name.Duplicate || !config.CheckDuplicates() {
		return
	}
	first, seen := p.names[name.Name]
	at := name.At
	known, static := p.known[name.Name]
	switch {
	case !seen:
		p.names[name.Name] = at
		if !static {
			return
		}
		first, at = known.First, known.Second
	case static:
		return
	}
	p.broken[pkg] = true
	p.count++
	p.failed++
	message := fmt.Sprintf("Duplicate at file://%s", first)
	p.send(Event{
		Type:       TypeFail,
		Test:       label,
		Package:    pkg,
		Count:      p.count,
		Message:    message,
		Operator:   "fail",
		At:         at,
		ErrorStack: "    at file://" + first,
	})
	p.end(label, true, false)
}

var noise = []string{"=== RUN", "=== PAUSE", "=== CONT", "=== NAME", "--- PASS", "--- FAIL", "--- SKIP", "TAPE_BLOCK:", "TAPE_NAME:", "TAPE_OK:", "TAPE_LAST:", "TAPE_COMMENT:", "TAPE_ONLY_NAME:", "TAPE:{"}

func userOutput(outputs []string) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(strings.Join(outputs, ""), "\n"), "\n") {
		if line == "" && len(lines) == 0 {
			continue
		}
		if !slices.ContainsFunc(noise, func(mark string) bool { return strings.Contains(line, mark) }) {
			lines = append(lines, line)
		}
	}
	return strings.Join(userFrames(lines), "\n")
}

var runtimeFrames = []string{"testing.", "runtime.", "runtime/", "panic(", "created by testing."}

func userFrames(lines []string) []string {
	var kept []string
	for i := 0; i < len(lines); i++ {
		hidden := slices.ContainsFunc(runtimeFrames, func(prefix string) bool { return strings.HasPrefix(lines[i], prefix) })
		if !hidden {
			kept = append(kept, lines[i])
			continue
		}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "\t") {
			i++
		}
	}
	return kept
}

// decodeTestName converts "TestFoo/scope:_bar_baz" → "scope: bar baz".
func decodeTestName(test string) string {
	if i := strings.Index(test, "/"); i >= 0 {
		test = test[i+1:]
	}
	return strings.ReplaceAll(test, "_", " ")
}

func isLast(outputs []string) bool {
	return strings.Contains(strings.Join(outputs, ""), "TAPE_LAST:")
}

func blockOf(block, count int) int {
	if block == count {
		return 0
	}
	return block
}

type assert struct {
	tape    *tapeLine
	at      string
	message string
}

type parsedOutput struct {
	name     *testName
	asserts  []assert
	comments []string
	isBlock  bool
}

func payload(line, mark string, target any) bool {
	_, after, found := strings.Cut(line, mark)
	return found && json.Unmarshal([]byte(strings.TrimSpace(after)), target) == nil
}

func parseOutput(outputs []string) parsedOutput {
	var parsed parsedOutput
	previous := ""
	for _, line := range strings.Split(strings.Join(outputs, ""), "\n") {
		var name testName
		var message struct{ Message string }
		switch {
		case strings.Contains(line, "TAPE_BLOCK:"):
			parsed.isBlock = true
		case payload(line, "TAPE_NAME:", &name):
			parsed.name = &name
		case payload(line, "TAPE_COMMENT:", &message):
			parsed.comments = append(parsed.comments, message.Message)
		case strings.Contains(line, "TAPE_OK:"):
			payload(line, "TAPE_OK:", &message)
			parsed.asserts = append(parsed.asserts, assert{message: message.Message})
		default:
			if tape, at := parseTapeLine([]string{previous, line}); tape != nil {
				if tape.At != "" {
					at = tape.At
				}
				parsed.asserts = append(parsed.asserts, assert{tape: tape, at: at})
				previous = ""
				continue
			}
			previous = line
		}
	}
	return parsed
}

// parseTapeLine scans output lines for a TAPE: JSON sentinel.
// Returns the parsed tapeLine and the at field (file.go:N:) if found.
// go test -json wraps t.Log output with a file:line prefix:
//
//	"    foo_test.go:12: TAPE:{...}\n"
//
// so the prefix is stripped (and remembered as At) before the sentinel is
// matched. Lines without the prefix (plain "    TAPE:{...}") also match.
const tapePrefix = "TAPE:"

func parseTapeLine(outputs []string) (*tapeLine, string) {
	var tl tapeLine
	at := ""
	for _, line := range outputs {
		// strip leading whitespace that go test -json adds around t.Log
		trimmed := strings.TrimSpace(line)
		rest := trimmed
		if at == "" && !strings.HasPrefix(trimmed, tapePrefix) {
			if a := parseAt(trimmed); a != "" {
				at = a
				if i := strings.Index(trimmed, a); i >= 0 {
					rest = strings.TrimSpace(strings.TrimPrefix(trimmed[i+len(a):], ":"))
				}
			}
		}
		if strings.HasPrefix(rest, tapePrefix) {
			payload := rest[len(tapePrefix):]
			if err := json.Unmarshal([]byte(payload), &tl); err == nil {
				return &tl, at
			}
		}
	}
	return nil, ""
}

// parseAt extracts "file.go:N:" from a line like "    foo_test.go:12: ".
func parseAt(line string) string {
	// look for <name>.go:<digits>: pattern
	for _, part := range strings.Fields(line) {
		if strings.Contains(part, ".go:") {
			// strip trailing colon if present
			return strings.TrimRight(part, ":")
		}
	}
	return ""
}
