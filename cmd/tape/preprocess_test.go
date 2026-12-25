package main

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestPreprocessCFlag(t *testing.T) {
	Test(t, "preprocess: -c sets coverage enabled", func(t *T) {
		opts, _ := preprocess([]string{"-c"})
		t.Ok(opts.enabled)
		t.End()
	})
}

func TestPreprocessCoverageFlag(t *testing.T) {
	Test(t, "preprocess: --coverage sets coverage enabled", func(t *T) {
		opts, _ := preprocess([]string{"--coverage"})
		t.Ok(opts.enabled)
		t.End()
	})
}

func TestPreprocessCFlagDefaultFormat(t *testing.T) {
	Test(t, "preprocess: -c defaults format to lines", func(t *T) {
		opts, _ := preprocess([]string{"-c"})
		t.Equal(opts.format, "lines")
		t.End()
	})
}

func TestPreprocessCFlagEqualFormat(t *testing.T) {
	Test(t, "preprocess: -c=json-lines sets format", func(t *T) {
		opts, _ := preprocess([]string{"-c=json-lines"})
		t.Equal(opts.format, "json-lines")
		t.End()
	})
}

func TestPreprocessCFlagSpaceFormat(t *testing.T) {
	Test(t, "preprocess: -c code-frame sets format", func(t *T) {
		opts, _ := preprocess([]string{"-c", "code-frame"})
		t.Equal(opts.format, "code-frame")
		t.End()
	})
}

func TestPreprocessCoverageEqualFormat(t *testing.T) {
	Test(t, "preprocess: --coverage=json-lines sets format", func(t *T) {
		opts, _ := preprocess([]string{"--coverage=json-lines"})
		t.Equal(opts.format, "json-lines")
		t.End()
	})
}

func TestPreprocessRFlag(t *testing.T) {
	Test(t, "preprocess: -r sets report enabled", func(t *T) {
		opts, _ := preprocess([]string{"--report"})
		t.Ok(opts.report)
		t.End()
	})
}

func TestPreprocessRFlagDefaultPath(t *testing.T) {
	Test(t, "preprocess: -r defaults path to coverage.lcov", func(t *T) {
		opts, _ := preprocess([]string{"--report"})
		t.Equal(opts.path, "coverage.lcov")
		t.End()
	})
}

func TestPreprocessRFlagEqualPath(t *testing.T) {
	Test(t, "preprocess: -r=lcov.info sets path", func(t *T) {
		opts, _ := preprocess([]string{"--report=lcov.info"})
		t.Equal(opts.path, "lcov.info")
		t.End()
	})
}

func TestPreprocessReportFlagEqualPath(t *testing.T) {
	Test(t, "preprocess: --report=out.lcov sets path", func(t *T) {
		opts, _ := preprocess([]string{"--report=out.lcov"})
		t.Equal(opts.path, "out.lcov")
		t.End()
	})
}

func TestPreprocessCRCombined(t *testing.T) {
	Test(t, "preprocess: -c -r sets both enabled and report", func(t *T) {
		opts, _ := preprocess([]string{"-c", "--report"})
		t.Ok(opts.enabled && opts.report)
		t.End()
	})
}

func TestPreprocessCoverageReportLong(t *testing.T) {
	Test(t, "preprocess: --coverage --report sets both", func(t *T) {
		opts, _ := preprocess([]string{"--coverage", "--report"})
		t.Ok(opts.enabled && opts.report)
		t.End()
	})
}

func TestPreprocessCFlagDoesNotConsumeRFlag(t *testing.T) {
	Test(t, "preprocess: -c does not eat -r as format value", func(t *T) {
		opts, _ := preprocess([]string{"-c", "--report"})
		t.Equal(opts.format, "lines")
		t.End()
	})
}

func TestPreprocessRFlagDoesNotConsumePath(t *testing.T) {
	Test(t, "preprocess: bare -r does not consume next arg as path", func(t *T) {
		_, rest := preprocess([]string{"--report", "./pkg/..."})
		t.Equal(rest[0], "./pkg/...")
		t.End()
	})
}

func TestPreprocessRestPassthrough(t *testing.T) {
	Test(t, "preprocess: unknown flags pass through to rest", func(t *T) {
		_, rest := preprocess([]string{"-f", "tap", "-c", "--report"})
		t.Equal(rest[0], "-f")
		t.End()
	})
}

func TestPreprocessRestLength(t *testing.T) {
	Test(t, "preprocess: -f tap produces two rest args", func(t *T) {
		_, rest := preprocess([]string{"-f", "tap", "-c", "--report"})
		t.Equal(len(rest), 2)
		t.End()
	})
}

func TestPreprocessNoCoverageFlags(t *testing.T) {
	Test(t, "preprocess: no coverage flags leaves enabled false", func(t *T) {
		opts, _ := preprocess([]string{"-f", "tap"})
		t.NotOk(opts.enabled)
		t.End()
	})
}

func TestDirFromPatternDotDotDot(t *testing.T) {
	Test(t, "preprocess: ./... maps to .", func(t *T) {
		t.Equal(dirFromPattern("./..."), ".")
		t.End()
	})
}

func TestDirFromPatternDot(t *testing.T) {
	Test(t, "preprocess: . maps to .", func(t *T) {
		t.Equal(dirFromPattern("."), ".")
		t.End()

	})
}

func TestDirFromPatternSubpackage(t *testing.T) {
	Test(t, "preprocess: ./internal/foo maps to ./internal/foo", func(t *T) {
		t.Equal(dirFromPattern("./internal/foo"), "./internal/foo")
		t.End()
	})
}

func TestDirFromPatternSubpackageRecursive(t *testing.T) {
	Test(t, "preprocess: ./internal/foo/... maps to ./internal/foo", func(t *T) {
		t.Equal(dirFromPattern("./internal/foo/..."), "./internal/foo")
		t.End()
	})
}

// ---------------------------------------------------------------------------
// uniquePkgDirs
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// resolveSelections — glob arguments
// ---------------------------------------------------------------------------

func TestResolveSelectionsNoArgs(t *testing.T) {
	Test(t, "preprocess: no args default to ./...", func(t *T) {
		sel, err := resolveSelections(nil)
		t.DeepEqual(sel.pkgs, []string{"./..."})
		if err != nil {
			t.TB().Fatalf("unexpected error: %v", err)
		}
		t.End()
	})
}

func TestResolveSelectionsPatternPassthrough(t *testing.T) {
	Test(t, "preprocess: package pattern passes through untouched", func(t *T) {
		sel, err := resolveSelections([]string{"./internal/foo/..."})
		t.DeepEqual(sel.pkgs, []string{"./internal/foo/..."})
		if err != nil {
			t.TB().Fatalf("unexpected error: %v", err)
		}
		t.End()
	})
}

func TestResolveSelectionsGlobExpandsToPkgs(t *testing.T) {
	Test(t, "preprocess: glob expands to unique package dirs", func(t *T) {
		dir := t.TB().TempDir()
		old, _ := os.Getwd()
		os.Chdir(dir)
		defer os.Chdir(old)

		for _, pkg := range []string{"internal/ast", "internal/config"} {
			os.MkdirAll(filepath.Join(dir, pkg), 0o755)
			os.WriteFile(filepath.Join(dir, pkg, "x_test.go"), []byte("package x\n"), 0o644)
		}
		os.WriteFile(filepath.Join(dir, "README.md"), []byte(""), 0o644)

		sel, err := resolveSelections([]string{"internal/**/*_test.go"})
		if err != nil {
			t.TB().Fatalf("unexpected error: %v", err)
		}
		t.DeepEqual(sel.pkgs, []string{"./internal/ast", "./internal/config"})
		t.End()
	})
}

func TestResolveSelectionsGlobCollectsFiles(t *testing.T) {
	Test(t, "preprocess: glob collects matched _test.go files", func(t *T) {
		dir := t.TB().TempDir()
		old, _ := os.Getwd()
		os.Chdir(dir)
		defer os.Chdir(old)

		os.MkdirAll(filepath.Join(dir, "pkg"), 0o755)
		os.WriteFile(filepath.Join(dir, "pkg", "a_test.go"), []byte("package pkg\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "pkg", "main.go"), []byte("package pkg\n"), 0o644)

		sel, err := resolveSelections([]string{"pkg/*_test.go"})
		if err != nil {
			t.TB().Fatalf("unexpected error: %v", err)
		}
		t.Equal(len(sel.files), 1)
		t.End()
	})
}

func TestResolveSelectionsUnmatchedGlobErrors(t *testing.T) {
	Test(t, "preprocess: unmatched glob is an error", func(t *T) {
		dir := t.TB().TempDir()
		old, _ := os.Getwd()
		os.Chdir(dir)
		defer os.Chdir(old)

		_, err := resolveSelections([]string{"nope/**/*_test.go"})
		t.Ok(err != nil)
		t.End()
	})
}

func TestResolveSelectionsGlobScanRootIsCommonDir(t *testing.T) {
	Test(t, "preprocess: glob scan root is the common directory", func(t *T) {
		dir := t.TB().TempDir()
		old, _ := os.Getwd()
		os.Chdir(dir)
		defer os.Chdir(old)

		for _, pkg := range []string{"internal/ast", "internal/config"} {
			os.MkdirAll(filepath.Join(dir, pkg), 0o755)
			os.WriteFile(filepath.Join(dir, pkg, "x_test.go"), []byte("package x\n"), 0o644)
		}

		sel, err := resolveSelections([]string{"internal/**/*_test.go"})
		if err != nil {
			t.TB().Fatalf("unexpected error: %v", err)
		}
		t.Equal(sel.dir, "internal")
		t.End()
	})
}

// ---------------------------------------------------------------------------
// commonRoot
// ---------------------------------------------------------------------------

func TestCommonRootSharedPrefix(t *testing.T) {
	Test(t, "preprocess: commonRoot returns shared prefix", func(t *T) {
		t.Equal(commonRoot([]string{"./a/b/x", "./a/c/y"}), "a")
		t.End()
	})
}

func TestCommonRootDisjoint(t *testing.T) {
	Test(t, "preprocess: commonRoot of disjoint paths is .", func(t *T) {
		t.Equal(commonRoot([]string{"a/x", "b/y"}), ".")
		t.End()
	})
}

func TestHasGlobMeta(t *testing.T) {
	Test(t, "preprocess: detects glob metacharacters", func(t *T) {
		t.Ok(hasGlobMeta("**/*_test.go") && !hasGlobMeta("./..."))
		t.End()
	})
}
