package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestGapsSelections(t *testing.T) {
	_, badGlob := resolveSelections([]string{"["})
	mixed, _ := resolveSelections([]string{"*.go"})
	wd, _ := os.Getwd()
	absolute, _ := resolveSelections([]string{filepath.Join(wd, "*_test.go")})
	root := commonRoot(nil)

	Test(t, "gaps: a broken glob is an error", func(t *T) {
		t.Ok(badGlob != nil)
	})
	Test(t, "gaps: a glob keeps only test files", func(t *T) {
		t.DeepEqual(mixed.pkgs, []string{"."})
	})
	Test(t, "gaps: an absolute glob keeps the absolute directory", func(t *T) {
		t.DeepEqual(absolute.pkgs, []string{"./" + filepath.ToSlash(wd)})
	})
	Test(t, "gaps: no paths have the current root", func(t *T) {
		t.Equal(root, ".")
	})
}

func TestGapsInterruptWithoutTemp(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("TMP", os.Getenv("TMPDIR"))
	_, err := watchInterrupt(false)

	Test(t, "gaps: no temporary directory is an error", func(t *T) {
		t.Ok(err != nil)
	})
}

func TestGapsCollectSkipsText(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\necho text\necho '{\"Output\":\"TAPE_ONLY_NAME:\\\"one\\\"\"}'\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	names, _ := collectOnly(nil)

	Test(t, "gaps: collect skips lines that are not JSON", func(t *T) {
		t.DeepEqual(names, []string{"one"})
	})
}
