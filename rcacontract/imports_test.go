package rcacontract

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The package may import the standard library only, test files included, so
// it can be vendored unchanged. Hand-written rather than on a repo helper: a
// gate proving the package imports no repo code must not import repo code
// (which is also why it does not read through repowalk.ParseDir).

// nonStdlibImports is every import under dir whose first path segment holds a
// dot (a module path), and how many files were read.
func nonStdlibImports(t *testing.T, dir string) (violations []string, files int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		name := filepath.Join(dir, e.Name())
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		files++
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				violations = append(violations, name+": unparseable import "+imp.Path.Value)
				continue
			}
			if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
				violations = append(violations, name+" imports "+path)
			}
		}
	}
	return violations, files
}

func TestPackageImportsOnlyStdlib(t *testing.T) {
	violations, files := nonStdlibImports(t, ".")
	for _, v := range violations {
		t.Errorf("%s; this package must depend on the standard library only", v)
	}
	if files < 10 {
		t.Errorf("read only %d files; the gate is not reading the whole package", files)
	}
}

func TestImportGateRefusesAModuleImport(t *testing.T) {
	violations, files := nonStdlibImports(t, "testdata/badimport")
	if files != 1 || len(violations) != 1 || !strings.Contains(violations[0], "example.invalid/notstdlib") {
		t.Errorf("the gate over a file importing a module path read %d files and reported %v; want that one import", files, violations)
	}
}
