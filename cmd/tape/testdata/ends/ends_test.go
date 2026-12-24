package ends

import (
	"fmt"
	"os"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestEnds(t *testing.T) {
	Test(t, "ends: passes", func(t *T) {
		t.Ok(true)
	})
}

func TestMain(m *testing.M) {
	CallWhenTestsEnds("TAPE_TESTDATA_ENDS", func() int {
		fmt.Println("tests ends")
		return 7
	})
	os.Exit(Main(m))
}
