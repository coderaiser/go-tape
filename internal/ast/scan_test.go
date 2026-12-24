package ast_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/coderaiser/go-tape"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

const scanned = `package a

import "testing"

func TestA(t *testing.T) {
	name := "b: c"
	Test(t, name, nil)
	Test.Only(t, name, nil)
	Test.Skip(t, "b: d", nil)
}
`

func write(dir, name, content string) string {
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o600)
	return path
}

func TestScan(t *testing.T) {
	dir := t.TempDir()
	good := write(dir, "a_test.go", scanned)
	ignored := write(dir, "b_test.go", "//go:build ignore\n\n"+scanned)
	total, dynamic, _ := tapeast.ScanCalls(dir, nil)
	files, _ := tapeast.ScanFiles([]string{good, ignored})
	_, missing := tapeast.ScanFiles([]string{filepath.Join(dir, "none")})
	bad := write(t.TempDir(), "c_test.go", "package")
	_, invalid := tapeast.ScanFiles([]string{bad})
	_, _, invalidDir := tapeast.ScanCalls(filepath.Dir(bad), nil)

	Test(t, "ast: scan counts every call", func(t *T) {
		t.Equal(total, 3)
	})
	Test(t, "ast: scan sees a dynamic only", func(t *T) {
		t.Ok(dynamic)
	})
	Test(t, "ast: scan files skips ignored", func(t *T) {
		t.Equal(files, 3)
	})
	Test(t, "ast: scan errors", func(t *T) {
		t.DeepEqual([]bool{missing != nil, invalid != nil, invalidDir != nil}, []bool{true, true, true})
	})
}
