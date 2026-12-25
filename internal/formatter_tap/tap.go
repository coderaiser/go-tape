package formatter_tap

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/coderaiser/go-tape/internal/stream"
)

// TAPFormatter outputs TAP version 13.
type TAPFormatter struct{ stopped int }

func New() *TAPFormatter { return &TAPFormatter{} }

func (f *TAPFormatter) Stop(count int) { f.stopped = count }

func (f *TAPFormatter) Start() string { return "TAP version 13\n" }

// Event dispatches on e.Type and returns a TAP line or block.
func (f *TAPFormatter) Event(e stream.Event) string {
	switch e.Type {
	case stream.TypeTest:
		return fmt.Sprintf("# %s\n", e.Test)
	case stream.TypeTestEnd:
		if e.Fail || e.Skipped || e.Empty {
			return ""
		}
		return fmt.Sprintf("ok %d %s\n", e.Count, Message(e))
	case stream.TypeFail:
		return Block(e, true)
	case stream.TypeUnknownFail:
		return fmt.Sprintf("# %s\n", e.Test) + Block(e, true)
	case stream.TypeBuildError:
		return fmt.Sprintf("# build-error: %s\n%s\n", e.Package, e.Output)
	case stream.TypePackageError:
		return fmt.Sprintf("# package-error: %s\n%s\n", e.Package, e.Output)
	case stream.TypeComment:
		return fmt.Sprintf("# %s\n", e.Message)
	case stream.TypeOutput:
		return e.Output + "\n"
	}
	return ""
}

func Message(e stream.Event) string {
	if e.Type == stream.TypeUnknownFail || e.Message == "" {
		return e.Test
	}
	return e.Message
}

func Block(e stream.Event, stack bool) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "not ok %d %s\n", e.Count, Message(e))
	sb.WriteString("  ---\n")
	if e.Operator != "" {
		fmt.Fprintf(&sb, "    operator: %s\n", e.Operator)
	}
	switch {
	case isDiff(e.Output):
		sb.WriteString(Output(e.Output) + "\n")
	case e.Type == stream.TypeUnknownFail && e.Output != "":
		sb.WriteString("    output: |-\n")
		writeIndented(&sb, "      ", e.Output)
	case e.Output != "":
		fmt.Fprintf(&sb, "%s\n", strings.TrimRight(e.Output, "\n"))
	case e.Operator != "fail" && (e.Expected != nil || e.Result != nil):
		fmt.Fprintf(&sb, "    expected: |-\n      %s\n", Value(e.Expected))
		fmt.Fprintf(&sb, "    result: |-\n      %s\n", Value(e.Result))
	}
	if e.At != "" {
		fmt.Fprintf(&sb, "    %s\n", e.At)
	}
	if stack && e.ErrorStack != "" {
		sb.WriteString("    stack: |-\n")
		writeIndented(&sb, "      ", e.ErrorStack)
	}
	sb.WriteString("  ...\n")
	return sb.String()
}

func Value(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(b)
}

var diffLine = regexp.MustCompile("(?m)^(\x1b\\[3[12]m)?[-+] ")

func Output(output string) string {
	if !isDiff(output) {
		return output
	}
	var sb strings.Builder
	sb.WriteString("      diff: |-\n")
	writeIndented(&sb, "      ", output)
	return strings.TrimRight(sb.String(), "\n")
}

func isDiff(output string) bool {
	return diffLine.MatchString(output)
}

func writeIndented(sb *strings.Builder, indent, text string) {
	for line := range strings.SplitSeq(strings.TrimRight(text, "\n"), "\n") {
		sb.WriteString(indent + line + "\n")
	}
}

// End emits the TAP summary block.
func (f *TAPFormatter) End(passed, failed, skipped int) string {
	total := passed + failed
	if f.stopped > 0 {
		total = f.stopped
	}
	var sb strings.Builder
	sb.WriteString("\n")
	fmt.Fprintf(&sb, "1..%d\n", total)
	fmt.Fprintf(&sb, "# tests %d\n", total)
	fmt.Fprintf(&sb, "# pass %d\n", passed)
	if skipped > 0 {
		fmt.Fprintf(&sb, "# skip %d\n", skipped)
	}
	if failed > 0 {
		fmt.Fprintf(&sb, "# fail %d\n", failed)
	}
	sb.WriteString("\n")
	if failed == 0 {
		sb.WriteString("# ok\n\n")
	}
	return sb.String()
}
