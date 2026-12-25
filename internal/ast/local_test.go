package ast_test

import (
	"testing"

	. "github.com/coderaiser/go-tape"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

func TestScanLocalExtend(t *testing.T) {
	dir := t.TempDir()
	write(dir, "a_test.go", `package a

func TestA(t *testing.T) {
	check := Extend(factory)
	check(t, "b: c", nil)
}
`)
	total, _, _ := tapeast.ScanCalls(dir, nil)

	Test(t, "ast: scan: a local Extend is counted", func(t *T) {
		t.Equal(total, 1)
		t.End()
	})
}
