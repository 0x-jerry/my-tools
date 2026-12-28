package shell

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestArchitectureImports(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	fset := token.NewFileSet()
	for _, dir := range []string{"internal", "tools"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			isTest := strings.HasSuffix(path, "_test.go")
			file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, filepath.Dir(path))
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			pkgKind := "business"
			switch {
			case rel == "internal/components" || strings.HasPrefix(rel, "internal/components/"):
				pkgKind = "components"
			case rel == "internal/controller/shell" || strings.HasPrefix(rel, "internal/controller/shell/") ||
				rel == "internal/views" || strings.HasPrefix(rel, "internal/views/"):
				pkgKind = "shell"
			case isToolUI(rel):
				pkgKind = "toolview"
			}
			if isTest && pkgKind != "shell" {
				return nil
			}
			for _, imp := range file.Imports {
				importPath, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					return err
				}
				switch pkgKind {
				case "business":
					if isToolPackage(rel) && importPath == "my-tools/locales" {
						t.Errorf("%s imports app locales instead of its own tool locales", path)
					}
					if importPath == "github.com/egoist/mygo/ui" ||
						importPath == "github.com/egoist/mygo/style" ||
						importPath == "github.com/egoist/mygo" ||
						importPath == "my-tools/internal/components" ||
						importPath == "my-tools/internal/controller/shell" ||
						strings.HasPrefix(importPath, "my-tools/internal/controller/shell/") ||
						importPath == "my-tools/internal/views" ||
						strings.HasPrefix(importPath, "my-tools/internal/views/") {
						t.Errorf("%s imports UI package %q", path, importPath)
					}
				case "components":
					if (strings.HasPrefix(importPath, "my-tools/internal/") && !strings.HasPrefix(importPath, "my-tools/internal/components")) ||
						importPath == "my-tools/tools" || strings.HasPrefix(importPath, "my-tools/tools/") {
						t.Errorf("%s imports business package %q", path, importPath)
					}
				case "shell":
					if isToolImport(importPath) {
						t.Errorf("%s imports tool package %q", path, importPath)
					}
					if !isTest && forbiddenDataImport(importPath) {
						t.Errorf("%s imports forbidden package %q", path, importPath)
					}
				case "toolview":
					if isToolPackage(rel) && importPath == "my-tools/locales" {
						t.Errorf("%s imports app locales instead of its own tool locales", path)
					}
					if forbiddenDataImport(importPath) ||
						importPath == "my-tools/internal/controller/shell" ||
						strings.HasPrefix(importPath, "my-tools/internal/controller/shell/") ||
						importPath == "my-tools/internal/views" ||
						strings.HasPrefix(importPath, "my-tools/internal/views/") {
						t.Errorf("%s imports forbidden package %q", path, importPath)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func isToolPackage(rel string) bool {
	return rel == "tools" || strings.HasPrefix(rel, "tools/")
}

func isToolUI(rel string) bool {
	parts := strings.Split(rel, "/")
	return len(parts) >= 3 && parts[0] == "tools" && parts[2] == "views"
}

func isToolImport(importPath string) bool {
	return importPath == "my-tools/tools" || strings.HasPrefix(importPath, "my-tools/tools/")
}

func forbiddenDataImport(importPath string) bool {
	return importPath == "database/sql" ||
		importPath == "net/http" ||
		importPath == "my-tools/internal/database" ||
		strings.HasPrefix(importPath, "my-tools/internal/database/") ||
		importPath == "my-tools/tools/vocab/dictionary" ||
		strings.HasPrefix(importPath, "my-tools/tools/vocab/dictionary/")
}
