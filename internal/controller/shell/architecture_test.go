package shell

import (
	"bufio"
	"bytes"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestArchitectureImports(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	fset := token.NewFileSet()
	for _, dir := range []string{"internal", "tools", "tools_kit"} {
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
			case isToolKitUI(rel):
				pkgKind = "kitview"
			case isToolKitPackage(rel):
				pkgKind = "kit"
			}
			if owner, ok := toolOwner(rel); ok {
				for _, imp := range file.Imports {
					importPath, err := strconv.Unquote(imp.Path.Value)
					if err != nil {
						return err
					}
					if other, ok := toolImportOwner(importPath); ok && other != owner {
						t.Errorf("%s imports another tool package %q", path, importPath)
					}
				}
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
				case "kit":
					if isUIOrToolImport(importPath) {
						t.Errorf("%s imports UI or tool package %q", path, importPath)
					}
				case "kitview":
					if isToolImport(importPath) || forbiddenDataImport(importPath) ||
						importPath == "my-tools/locales" ||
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

func isToolKitPackage(rel string) bool {
	return rel == "tools_kit" || strings.HasPrefix(rel, "tools_kit/")
}

func isToolKitUI(rel string) bool {
	parts := strings.Split(rel, "/")
	return len(parts) >= 3 && parts[0] == "tools_kit" && parts[2] == "views"
}

func isUIOrToolImport(importPath string) bool {
	return importPath == "github.com/egoist/mygo" ||
		importPath == "github.com/egoist/mygo/ui" ||
		importPath == "github.com/egoist/mygo/style" ||
		importPath == "my-tools/internal/components" ||
		strings.HasPrefix(importPath, "my-tools/internal/components/") ||
		importPath == "my-tools/internal/controller/shell" ||
		strings.HasPrefix(importPath, "my-tools/internal/controller/shell/") ||
		importPath == "my-tools/internal/views" ||
		strings.HasPrefix(importPath, "my-tools/internal/views/") ||
		isToolImport(importPath)
}

func forbiddenDataImport(importPath string) bool {
	return importPath == "database/sql" ||
		importPath == "net/http" ||
		importPath == "my-tools/internal/database" ||
		strings.HasPrefix(importPath, "my-tools/internal/database/") ||
		importPath == "my-tools/tools/vocab/dictionary" ||
		strings.HasPrefix(importPath, "my-tools/tools/vocab/dictionary/")
}

func TestGoFileLength(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "build" || d.Name() == ".tmp" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isGeneratedGo(data) {
			return nil
		}
		lines := bytes.Count(data, []byte("\n"))
		if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
			lines++
		}
		if lines > 400 {
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s has %d lines; maximum is 400", filepath.ToSlash(rel), lines)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isGeneratedGo(data []byte) bool {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "package ") {
			return false
		}
		if strings.Contains(line, "Code generated") && strings.Contains(line, "DO NOT EDIT") {
			return true
		}
	}
	return false
}

func toolOwner(rel string) (string, bool) {
	parts := strings.Split(rel, "/")
	if len(parts) < 2 || parts[0] != "tools" || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func toolImportOwner(importPath string) (string, bool) {
	rest, ok := strings.CutPrefix(importPath, "my-tools/tools/")
	if !ok || rest == "" {
		return "", false
	}
	owner, _, _ := strings.Cut(rest, "/")
	if owner == "" {
		return "", false
	}
	return owner, true
}
