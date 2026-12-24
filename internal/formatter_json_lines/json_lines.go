package formatter_json_lines

import (
	"encoding/json"

	"github.com/coderaiser/go-tape/internal/stream"
)

// JSONLinesFormatter emits one JSON object per event.
type JSONLinesFormatter struct {
	total   int
	stopped int
}

func New(total int) *JSONLinesFormatter {
	return &JSONLinesFormatter{total: total}
}

func (f *JSONLinesFormatter) Stop(count int) { f.stopped = count }

// Event marshals the stream.Event directly — the schema is already json-lines.
func (f *JSONLinesFormatter) Event(e stream.Event) string {
	b, _ := json.Marshal(e)
	return string(b) + "\n"
}

// End emits the final summary object.
func (f *JSONLinesFormatter) End(passed, failed, skipped int) string {
	count := passed + failed
	if f.stopped > 0 {
		count = f.stopped
	}
	b, _ := json.Marshal(map[string]any{
		"type":    stream.TypeEnd,
		"count":   count,
		"passed":  passed,
		"failed":  failed,
		"skipped": skipped,
	})
	return string(b) + "\n"
}
