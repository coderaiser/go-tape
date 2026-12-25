package formatter_json_lines

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/coderaiser/go-tape/internal/formatter_tap"
	"github.com/coderaiser/go-tape/internal/stream"
)

type JSONLinesFormatter struct {
	total    int
	stopped  int
	failures strings.Builder
}

func New(total int) *JSONLinesFormatter {
	return &JSONLinesFormatter{total: total}
}

func (f *JSONLinesFormatter) Stop(count int) { f.stopped = count }

type testLine struct {
	Count  int    `json:"count"`
	Total  int    `json:"total"`
	Failed int    `json:"failed"`
	Test   string `json:"test"`
}

type failLine struct {
	Test       string  `json:"test"`
	At         string  `json:"at"`
	Count      int     `json:"count"`
	Message    string  `json:"message"`
	Operator   string  `json:"operator"`
	Result     *string `json:"result,omitempty"`
	Expected   *string `json:"expected,omitempty"`
	ErrorStack string  `json:"errorStack"`
	Output     string  `json:"output"`
}

type endLine struct {
	Count   int `json:"count"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

func line(value any) string {
	b, _ := json.Marshal(value)
	return string(b) + "\n"
}

func (f *JSONLinesFormatter) Event(e stream.Event) string {
	switch e.Type {
	case stream.TypeTestEnd:
		if e.Skipped || e.Partial || os.Getenv("TAPE_JSON_LINES_FAIL") != "" {
			return ""
		}
		return line(testLine{e.Count, f.total, e.Failed, e.Test})
	case stream.TypeFail, stream.TypeUnknownFail:
		var result, expected *string
		if e.Operator != "fail" {
			actual, wanted := formatter_tap.Value(e.Result), formatter_tap.Value(e.Expected)
			result, expected = &actual, &wanted
		}
		f.failures.WriteString(line(failLine{
			Test:       e.Test,
			At:         e.At,
			Count:      e.Count,
			Message:    formatter_tap.Message(e),
			Operator:   e.Operator,
			Result:     result,
			Expected:   expected,
			ErrorStack: e.ErrorStack,
			Output:     formatter_tap.Output(e.Output),
		}))
	case stream.TypeBuildError, stream.TypePackageError:
		f.failures.WriteString(line(failLine{Test: e.Package, Message: e.Type, Operator: "fail", Output: e.Output}))
	}
	return ""
}

func (f *JSONLinesFormatter) End(passed, failed, skipped int) string {
	count := passed + failed
	if f.stopped > 0 {
		count = f.stopped
	}
	return f.failures.String() + line(endLine{count, passed, failed, skipped})
}
