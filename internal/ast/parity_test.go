package ast_test

import (
	"os"
	"testing"

	. "github.com/coderaiser/go-tape"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

func TestParityExtended(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/a_test.go", `
		package p

		var (
			First  = Extend(factory)
			Second = tape.Extend(factory)
			other  = 1
		)
	`)
	writeFile(t, dir+"/b_test.go", `
		package p

		func TestB(t *testing.T) {
			First(t, "b: one", nil)
			Second.Only(t, "b: two", nil)
		}
	`)

	err := tapeast.LoadExtended(dir, nil)
	calls, _ := tapeast.FindTestsWithLocations(dir, nil)

	empty := t.TempDir()
	tapeast.LoadExtended(empty, nil)

	Test(t, "ast: extended: calls of an extended test are found", func(t *T) {
		t.Equal(len(calls), 2)
		t.End()
	})
	Test(t, "ast: extended: no error", func(t *T) {
		t.Ok(err == nil)
		t.End()
	})
}

func TestParityExtendedInvalid(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(dir+"/a_test.go", []byte("package"), 0o644)
	err := tapeast.LoadExtended(dir, nil)

	Test(t, "ast: extended: invalid source", func(t *T) {
		t.Ok(err != nil)
		t.End()
	})
}
