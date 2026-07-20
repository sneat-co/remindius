// Copyright 2026 Sneat.co

package backend_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestExtensionBackendDoesNotDependOnAnotherExtensionImplementation keeps the
// Remindius application module independently movable. Platform/core packages
// are allowed; another extension's concrete backend is not.
func TestExtensionBackendDoesNotDependOnAnotherExtensionImplementation(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Dir(currentFile)
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(file) != ".go" {
			return nil
		}
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, importSpec := range parsed.Imports {
			assertBackendImportAllowed(t, file, importPath(importSpec))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func importPath(spec *ast.ImportSpec) string {
	path, _ := strconv.Unquote(spec.Path.Value)
	return path
}

func assertBackendImportAllowed(t *testing.T, file, path string) {
	t.Helper()
	const extensionBackend = "github.com/sneat-co/"
	if !strings.HasPrefix(path, extensionBackend) || !strings.Contains(path, "/backend") {
		return
	}
	if strings.HasPrefix(path, "github.com/sneat-co/remindius/backend") {
		return
	}
	t.Fatalf("%s imports sibling concrete extension backend %q", file, path)
}
