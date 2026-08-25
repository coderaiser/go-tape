//go:build ignore

package fixture

import (
	Test "github.com/coderaiser/go-tape"
	"testing"
)

func TestCrossParser(t *testing.T) {
	Test.Only(t, "parser: run action", func(t *Test.T) { t.Ok(true); t.End() })
}

func TestCrossRunner(t *testing.T) {
	Test.Only(t, "runner: starts", func(t *Test.T) { t.Ok(true); t.End() })
}
