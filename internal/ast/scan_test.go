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

	Test(t, "ast: scan counts each call that runs", func(t *T) {
		t.Equal(total, 2)
	})
	Test(t, "ast: scan sees a dynamic only", func(t *T) {
		t.Ok(dynamic)
	})
	Test(t, "ast: scan files skips ignored", func(t *T) {
		t.Equal(files, 2)
	})
	Test(t, "ast: scan errors", func(t *T) {
		t.DeepEqual([]bool{missing != nil, invalid != nil, invalidDir != nil}, []bool{true, true, true})
	})
}

func scanNames(t *testing.T, body string) bool {
	dir := t.TempDir()
	write(dir, "a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n"+body+"\n}\n")
	dynamic, _ := tapeast.HasDynamicNames(dir, nil)
	return dynamic
}

func TestScanDynamicNames(t *testing.T) {
	counted := scanNames(t, `for i := 0; i < 2; i++ { Test(t, "b: c", nil) }`)
	ranged := scanNames(t, `for range 2 { Test(t, "b: c", nil) }`)
	variable := scanNames(t, `Test(t, name, nil)`)
	literals := scanNames(t, `for range 2 { check(t) }; Test(t, "b: c", nil)`)
	bad := t.TempDir()
	write(bad, "c_test.go", "package")
	_, invalid := tapeast.HasDynamicNames(bad, nil)

	Test(t, "ast: names are dynamic in loops and variables", func(t *T) {
		t.DeepEqual([]bool{counted, ranged, variable, literals, invalid != nil}, []bool{true, true, true, false, true})
	})
}
