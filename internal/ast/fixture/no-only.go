//go:build ignore

package fixture

import (
	Test "github.com/coderaiser/go-tape"
	"testing"
)

func TestNoOnlyParser(t *testing.T) {
	Test(t, "parser: run action", func(t *Test.T) { t.Ok(true); t.End() })
	Test(t, "parser: fail action", func(t *Test.T) { t.Ok(true); t.End() })
}
