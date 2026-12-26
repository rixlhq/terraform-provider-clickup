package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const clickupV3ImportSuffix = "/internal/clickupv3"

func importsClickUpV3(file *ast.File) bool {
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err == nil && strings.HasSuffix(path, clickupV3ImportSuffix) {
			return true
		}
	}
	return false
}

func collectV3Operations(providerDir string) (map[string]struct{}, error) {
	called := make(map[string]struct{})
	entries, err := os.ReadDir(providerDir)
	if err != nil {
		return nil, fmt.Errorf("read provider dir %s: %w", providerDir, err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		filePath := filepath.Join(providerDir, entry.Name())
		file, err := parser.ParseFile(fset, filePath, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", filePath, err)
		}
		if !importsClickUpV3(file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			recvSel, ok := sel.X.(*ast.SelectorExpr)
			if !ok || recvSel.Sel.Name != "client" {
				return true
			}
			called[strings.ToLower(sel.Sel.Name)] = struct{}{}
			return true
		})
	}
	return called, nil
}
