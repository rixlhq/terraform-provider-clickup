package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var clientMethodToHTTP = map[string]string{
	"Get":    "GET",
	"Post":   "POST",
	"Put":    "PUT",
	"Patch":  "PATCH",
	"Delete": "DELETE",
}

func collectV2Implemented(providerDir, configPath string, stderr io.Writer) (map[endpointKey]struct{}, error) {
	implemented := make(map[endpointKey]struct{})
	if configPath != "" {
		if err := addConfigEndpoints(configPath, implemented, stderr); err != nil {
			return nil, err
		}
	}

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
		if importsClickUpV3(file) {
			continue
		}
		scanV2File(file, implemented)
	}
	return implemented, nil
}

func addConfigEndpoints(configPath string, dst map[endpointKey]struct{}, stderr io.Writer) error {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			_, _ = fmt.Fprintf(stderr, "warning: %s not found (gitignored intermediate); generated coverage relies on internal/provider/*.go\n", configPath)
			return nil
		}
		return fmt.Errorf("read config %s: %w", configPath, err)
	}
	var cfg struct {
		DataSources map[string]struct {
			Read struct {
				Path   string `json:"path"`
				Method string `json:"method"`
			} `json:"read"`
		} `json:"data_sources"`
		Resources map[string]map[string]json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return fmt.Errorf("decode config %s (expected JSON): %w", configPath, err)
	}
	for _, ds := range cfg.DataSources {
		addEndpoint(dst, ds.Read.Method, ds.Read.Path)
	}
	for _, res := range cfg.Resources {
		for _, kind := range []string{"create", "read", "update", "delete"} {
			rawOp, ok := res[kind]
			if !ok {
				continue
			}
			var ep struct {
				Path   string `json:"path"`
				Method string `json:"method"`
			}
			if err := json.Unmarshal(rawOp, &ep); err == nil {
				addEndpoint(dst, ep.Method, ep.Path)
			}
		}
	}
	return nil
}

func scanV2File(file *ast.File, dst map[endpointKey]struct{}) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			localPaths := collectLocalPathExprs(d.Body)
			scanV2Node(d.Body, localPaths, dst)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, val := range vs.Values {
						scanV2Node(val, nil, dst)
					}
				}
			}
		}
	}
}

func scanV2Node(root ast.Node, localPaths map[string]string, dst map[endpointKey]struct{}) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CompositeLit:
			scanCompositeLit(node, dst)
		case *ast.CallExpr:
			scanV2CallExpr(node, localPaths, dst)
		}
		return true
	})
}

func scanCompositeLit(lit *ast.CompositeLit, dst map[endpointKey]struct{}) {
	typeName := compositeTypeName(lit.Type)
	if typeName != "genericResource" && typeName != "associationResource" && typeName != "genericDataSource" {
		return
	}
	fields := stringFields(lit)
	switch typeName {
	case "genericDataSource":
		addEndpoint(dst, "GET", fields["path"])
	case "associationResource":
		addEndpoint(dst, "POST", fields["createPath"])
		addEndpoint(dst, "DELETE", fields["deletePath"])
	case "genericResource":
		addEndpoint(dst, "POST", fields["createPath"])
		addEndpoint(dst, "GET", fields["readPath"])
		addEndpoint(dst, fields["updateMethod"], fields["updatePath"])
		addEndpoint(dst, "DELETE", fields["deletePath"])
	}
}

func scanV2CallExpr(call *ast.CallExpr, localPaths map[string]string, dst map[endpointKey]struct{}) {
	if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "newRawJSONDataSource" && len(call.Args) >= 2 {
		if p, ok := stringLiteral(call.Args[1]); ok {
			addEndpoint(dst, "GET", p)
		}
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) < 2 {
		return
	}
	httpMethod, ok := clientMethodToHTTP[sel.Sel.Name]
	if !ok {
		return
	}
	recvSel, ok := sel.X.(*ast.SelectorExpr)
	if !ok || recvSel.Sel.Name != "client" {
		return
	}
	if p := resolvePathExpr(call.Args[1], localPaths); strings.HasPrefix(p, "/v2/") {
		addEndpoint(dst, httpMethod, p)
	}
}

func addEndpoint(dst map[endpointKey]struct{}, method, path string) {
	m := strings.ToUpper(strings.TrimSpace(method))
	p := normalizePath(path)
	if m == "" || p == "" {
		return
	}
	if _, ok := httpMethods[strings.ToLower(m)]; !ok {
		return
	}
	dst[endpointKey{method: m, path: p}] = struct{}{}
}
