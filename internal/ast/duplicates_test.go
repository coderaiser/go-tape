package ast_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

const repeated = `package a

func TestA(t *testing.T) {
	Test(t, "a: b", nil)
	Test(t, "a: b", nil)
	Test(t, "a: b", nil)
}
`

func TestFindDuplicates(t *testing.T) {
	dir := t.TempDir()
	file := write(dir, "a_test.go", repeated)
	all, _ := tapeast.FindDuplicates(dir, nil, nil)
	selected, _ := tapeast.FindDuplicates(dir, nil, []string{file})
	other, _ := tapeast.FindDuplicates(dir, nil, []string{"other_test.go"})
	broken := t.TempDir()
	write(broken, "b_test.go", "package")
	_, err := tapeast.FindDuplicates(broken, nil, nil)

	Test(t, "ast: duplicates: the second place", func(t *T) {
		t.Match(all["a: b"].Second, "a_test.go:5")
		t.End()
	})
	Test(t, "ast: duplicates: a selected file", func(t *T) {
		t.Equal(len(selected), 1)
		t.End()
	})
	Test(t, "ast: duplicates: a file that is not selected", func(t *T) {
		t.Equal(len(other), 0)
		t.End()
	})
	Test(t, "ast: duplicates: a broken file", func(t *T) {
		t.Ok(err)
		t.End()
	})
}
