package ast_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	. "github.com/coderaiser/go-tape"
	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

func TestGapsSources(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/a_test.go", "package p\n\nvar first = factory[int]()\n\nfunc TestA(t *testing.T) {\n\tTest(t, 1, nil)\n}\n")
	writeFile(t, dir+"/notes.txt", "text")
	writeFile(t, dir+"/ignored", "//go:build ignore\n\npackage p\n")
	writeFile(t, dir+"/broken", "broken")

	extended := tapeast.LoadExtended(dir, nil)
	calls, _ := tapeast.FindTestsWithLocations(dir, nil)
	_, only := tapeast.FindOnlyCalls(dir, nil)
	skipped, _ := tapeast.CountTestsInFiles([]string{dir + "/ignored"})
	_, broken := tapeast.CountTestsInFiles([]string{dir + "/broken"})

	Test(t, "gaps: a generic call is not an extend", func(t *T) {
		t.NotOk(extended)
	})
	Test(t, "gaps: a name that is not a string is kept", func(t *T) {
		t.Equal(calls[0].Name, "1")
	})
	Test(t, "gaps: other files are not scanned", func(t *T) {
		t.NotOk(only)
	})
	Test(t, "gaps: an ignored file has no tests", func(t *T) {
		t.Equal(skipped, 0)
	})
	Test(t, "gaps: a broken file is an error", func(t *T) {
		t.Ok(broken != nil)
	})
}

func TestGapsUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symlinks")
	}
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "a.go")); err != nil {
		t.Fatal(err)
	}
	_, err := tapeast.FindOnlyCalls(dir, nil)

	Test(t, "gaps: an unreadable file is an error", func(t *T) {
		t.Ok(err != nil)
	})
}

func TestGapsRemovedDirectory(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs a removed working directory")
	}
	root := t.TempDir()
	writeFile(t, root+"/a_test.go", "package p\n")
	if err := os.Mkdir(root+"/sub", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root + "/sub")
	t.Setenv("PWD", "")
	if err := os.Remove(root + "/sub"); err != nil {
		t.Fatal(err)
	}
	_, only := tapeast.FindOnlyCalls("..", nil)
	_, located := tapeast.FindTestsWithLocations("..", nil)

	Test(t, "gaps: no working directory is an error for only calls", func(t *T) {
		t.Ok(only != nil)
	})
	Test(t, "gaps: no working directory is an error for locations", func(t *T) {
		t.Ok(located != nil)
	})
}
