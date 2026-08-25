//go:build ignore

package fixture

import (
	tape "github.com/coderaiser/go-tape"
	"testing"
)

func TestDuplicates(t *testing.T) {
	tape.Test(t, "parser: run action", func(t *tape.T) { t.Ok(true); t.End() })
	tape.Test(t, "parser: run action", func(t *tape.T) { t.Ok(true); t.End() })
}
