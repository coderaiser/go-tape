package report_test

import (
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
	"github.com/coderaiser/go-tape/report"
)

func TestGaps(t *testing.T) {
	out := &strings.Builder{}
	report.Run(strings.NewReader(`{"Action":"skip","Package":"p","Test":"T/a"}`+"\n"), out, "tap", 1)

	Test(t, "report: a skip is counted", func(t *T) {
		t.Match(out.String(), "# skip 1")
	})
}
