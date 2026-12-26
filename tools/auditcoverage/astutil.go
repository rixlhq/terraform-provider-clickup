package main

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

func collectLocalPathExprs(body *ast.BlockStmt) map[string]string {
	paths := make(map[string]string)
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i := 0; i < len(assign.Lhs) && i < len(assign.Rhs); i++ {
			ident, ok := assign.Lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if p := resolvePathExpr(assign.Rhs[i], paths); strings.HasPrefix(p, "/v2/") {
				paths[ident.Name] = p
			}
		}
		return true
	})
	return paths
}

func resolvePathExpr(expr ast.Expr, locals map[string]string) string {
	if s, ok := stringLiteral(expr); ok {
		return s
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return locals[ident.Name]
	}
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD {
		return ""
	}
	return resolvePathExprPart(bin.X, locals) + resolvePathExprPart(bin.Y, locals)
}

func resolvePathExprPart(expr ast.Expr, locals map[string]string) string {
	if s, ok := stringLiteral(expr); ok {
		return s
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if p, ok := locals[ident.Name]; ok {
			return p
		}
		return "{}"
	}
	if bin, ok := expr.(*ast.BinaryExpr); ok && bin.Op == token.ADD {
		return resolvePathExprPart(bin.X, locals) + resolvePathExprPart(bin.Y, locals)
	}
	return "{}"
}

func compositeTypeName(expr ast.Expr) string {
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func stringFields(lit *ast.CompositeLit) map[string]string {
	fields := make(map[string]string)
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		keyIdent, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		if val, ok := stringLiteral(kv.Value); ok {
			fields[keyIdent.Name] = val
		}
	}
	return fields
}

func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return s, true
}
