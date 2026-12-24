package formatter_fail

import (
	"fmt"

	"github.com/coderaiser/go-tape/internal/formatter_tap"
	"github.com/coderaiser/go-tape/internal/stream"
)

// FailFormatter suppresses passing test output and prepends the test name
// to every fail block (used in CI mode).
type FailFormatter struct {
	*formatter_tap.TAPFormatter
}

func New() *FailFormatter {
	return &FailFormatter{TAPFormatter: formatter_tap.New()}
}

func (f *FailFormatter) Event(e stream.Event) string {
	switch e.Type {
	case stream.TypeTest:
		return ""
	case stream.TypeTestEnd:
		return ""
	case stream.TypeFail:
		return fmt.Sprintf("# %s\n", e.Test) + f.TAPFormatter.Event(e)
	default:
		return f.TAPFormatter.Event(e)
	}
}
