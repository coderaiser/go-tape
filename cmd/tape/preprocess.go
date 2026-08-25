package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

type coverageOpts struct {
	enabled bool
	format  string // "lines" | "code-frame" | "json-lines"
	report  bool
	path    string // default "coverage.lcov"
}

var coverageFormats = map[string]bool{
	"lines": true, "code-frame": true, "json-lines": true,
}

func preprocess(args []string) (coverageOpts, []string) {
	opts := coverageOpts{format: "lines", path: "coverage.lcov"}
	var rest []string
	i := 0
	for i < len(args) {
		a := args[i]
		switch {
		case a == "-c" || a == "--coverage":
			opts.enabled = true
			if i+1 < len(args) && coverageFormats[args[i+1]] {
				opts.format = args[i+1]
				i += 2
			} else {
				i++
			}
		case strings.HasPrefix(a, "-c="):
			opts.enabled = true
			opts.format = strings.TrimPrefix(a, "-c=")
			i++
		case strings.HasPrefix(a, "--coverage="):
			opts.enabled = true
			opts.format = strings.TrimPrefix(a, "--coverage=")
			i++
		case a == "-r" || a == "--report":
			opts.report = true
			i++
		case strings.HasPrefix(a, "-r="):
			opts.report = true
			opts.path = strings.TrimPrefix(a, "-r=")
			i++
		case strings.HasPrefix(a, "--report="):
			opts.report = true
			opts.path = strings.TrimPrefix(a, "--report=")
			i++
		default:
			rest = append(rest, a)
			i++
		}
	}
	return opts, rest
}

// dirFromPattern derives the filesystem directory to scan from a go test
// package pattern. "./..." and "." both map to ".".
// "./internal/foo/..." maps to "./internal/foo".
func dirFromPattern(path string) string {
	dir := strings.TrimSuffix(path, "/...")
	if dir == "" || dir == "." || dir == "./..." {
		return "."
	}
	return dir
}

// hasGlobMeta reports whether arg contains glob metacharacters.
func hasGlobMeta(arg string) bool {
	return strings.ContainsAny(arg, "*?[")
}

// selection is the resolved form of the CLI positional arguments:
// pkgs are passed to `go test`, files are the matched *_test.go paths
// (empty when only package patterns were given) and dir is the root
// used for AST scans (duplicates, Only calls, totals).
type selection struct {
	pkgs  []string
	files []string
	dir   string
}

// resolveSelections turns CLI positional arguments into a selection.
// Package patterns ("./...", ./pkg) pass through untouched; globs are
// expanded in-process and mapped to their unique package directories.
func resolveSelections(args []string) (selection, error) {
	if len(args) == 0 {
		return selection{pkgs: []string{"./..."}, dir: "."}, nil
	}

	var sel selection
	seen := make(map[string]bool)
	var roots []string
	sawGlob := false

	for _, arg := range args {
		if !hasGlobMeta(arg) {
			if !seen[arg] {
				seen[arg] = true
				sel.pkgs = append(sel.pkgs, arg)
			}
			roots = append(roots, dirFromPattern(arg))
			continue
		}
		sawGlob = true
		matches, err := doublestar.FilepathGlob(arg)
		if err != nil {
			return selection{}, err
		}
		for _, m := range matches {
			if !strings.HasSuffix(m, "_test.go") {
				continue
			}
			sel.files = append(sel.files, m)
			pkg := pkgFromDir(filepath.Dir(m))
			if !seen[pkg] {
				seen[pkg] = true
				sel.pkgs = append(sel.pkgs, pkg)
			}
			roots = append(roots, filepath.Dir(m))
		}
	}

	if sawGlob && len(sel.files) == 0 {
		return selection{}, fmt.Errorf("no test files match: %s", strings.Join(args, " "))
	}

	sel.dir = commonRoot(roots)
	return sel, nil
}

// pkgFromDir converts a directory path into a go test package argument.
func pkgFromDir(dir string) string {
	rel, err := filepath.Rel(".", dir)
	if err != nil {
		rel = dir
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == "" {
		return "."
	}
	return "./" + strings.TrimSuffix(rel, "/")
}

// commonRoot returns the deepest directory containing all given paths.
func commonRoot(paths []string) string {
	if len(paths) == 0 {
		return "."
	}
	prefix := strings.Split(filepath.ToSlash(filepath.Clean(paths[0])), "/")
	for _, p := range paths[1:] {
		parts := strings.Split(filepath.ToSlash(filepath.Clean(p)), "/")
		n := 0
		for n < len(prefix) && n < len(parts) && prefix[n] == parts[n] {
			n++
		}
		prefix = prefix[:n]
	}
	if len(prefix) == 0 || (len(prefix) == 1 && prefix[0] == ".") {
		return "."
	}
	return strings.Join(prefix, "/")
}

// uniquePkgDirs returns one "./rel/path/to/pkg" entry per unique package
// directory found in the Only calls, relative to the working directory.
// When all Only calls are in one package, returns a single entry.
func uniquePkgDirs(calls []tapeast.OnlyCall) []string {
	seen := make(map[string]bool)
	var dirs []string
	wd, _ := os.Getwd()
	for _, c := range calls {
		dir := filepath.Dir(c.File)
		rel, err := filepath.Rel(wd, dir)
		if err != nil {
			rel = dir
		}
		pkg := "./" + rel
		if !seen[pkg] {
			seen[pkg] = true
			dirs = append(dirs, pkg)
		}
	}
	return dirs
}
